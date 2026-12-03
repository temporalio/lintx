package repoconventions

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// timeSettings configures the time-skipping rules. Each rule
// reads only the fields it needs.
type timeSettings struct {
	// LogicalTypes name the types whose timestamps are logical.
	LogicalTypes []string `json:"logicalTypes"`
	// PhysicalTypes name the types whose timestamps are physical.
	PhysicalTypes []string `json:"physicalTypes"`
	// Conversions name the functions that convert between the clocks.
	Conversions []string `json:"conversions"`
	// Offset names the accumulated skipped duration.
	Offset string `json:"offset"`
	// AddTasks names the task-adding method of the physical types.
	AddTasks string `json:"addTasks"`
	// HistoricalFields name the fields holding historical timestamps.
	HistoricalFields []string `json:"historicalFields"`
	// TasksField names the field of a task-adding request that holds the
	// tasks.
	TasksField string `json:"tasksField"`
	// ImmediateCategories name the task categories whose tasks carry no
	// scheduled time: the shard stamps them when it adds them.
	ImmediateCategories []string `json:"immediateCategories"`
	// ConvertedTasks name the methods of the logical types that return
	// tasks their own task-adding method already converted.
	ConvertedTasks []string `json:"convertedTasks"`
}

// defaultTime returns the time-skipping rules' default settings.
func defaultTime() timeSettings {
	return timeSettings{
		LogicalTypes:     []string{"MutableState"},
		PhysicalTypes:    []string{"ShardContext"},
		Offset:           "AccumulatedSkippedDuration",
		AddTasks:         "AddTasks",
		HistoricalFields: []string{"StartTime"},
		TasksField:       "Tasks",
		ImmediateCategories: []string{
			"CategoryTransfer", "CategoryVisibility", "CategoryReplication", "CategoryOutbound",
		},
		ConvertedTasks: []string{"PopTasks"},
	}
}

// domain is the clock a timestamp expression comes from.
type domain int

// The clocks.
const (
	unknownDomain domain = iota
	logicalDomain
	physicalDomain
)

// String names the clock.
func (d domain) String() string {
	return [...]string{"unknown", "logical", "physical"}[d]
}

// domainOf returns the clock an expression's value comes from: the clock
// of the configured types whose fields or methods it uses. An expression
// that calls a conversion, or uses both clocks, is unknown.
func domainOf(info *types.Info, expr ast.Expr, settings timeSettings) domain {
	found := map[domain]bool{}
	converted := false
	ast.Inspect(expr, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			converted = converted || slices.Contains(settings.Conversions, syntax.CalleeName(node))
		case *ast.SelectorExpr:
			name := typeName(info.TypeOf(node.X))
			found[logicalDomain] = found[logicalDomain] || slices.Contains(settings.LogicalTypes, name)
			found[physicalDomain] = found[physicalDomain] || slices.Contains(settings.PhysicalTypes, name)
		}
		return true
	})
	if converted || found[logicalDomain] == found[physicalDomain] {
		return unknownDomain
	}
	if found[logicalDomain] {
		return logicalDomain
	}
	return physicalDomain
}

// mixingOperators are the binary operators that combine two timestamps.
func mixingOperators() []token.Token {
	return []token.Token{token.ADD, token.SUB, token.LSS, token.GTR, token.LEQ, token.GEQ, token.EQL, token.NEQ}
}

// comparisonMethods are the time.Time methods that combine two timestamps.
func comparisonMethods() []string {
	return []string{"Sub", "Before", "After", "Equal", "Compare"}
}

// timeDomainsDoc documents time-domain-mixing.
const timeDomainsDoc = "no arithmetic or comparison between logical and physical timestamps\n\n" +
	"An operand is logical when it uses a field or method of one of " +
	"settings.logicalTypes, physical when it uses one of settings.physicalTypes, " +
	"and unknown when it uses both, neither, or calls one of " +
	"settings.conversions. Flags +, -, comparisons, and the time.Time methods " +
	"Sub, Before, After, Equal and Compare when one side is logical and the " +
	"other physical. Values first stored in variables are not tracked."

// timeDomains flags expressions combining logical and physical timestamps.
func timeDomains(settings timeSettings) *analysis.Analyzer {
	return analyzer(idTimeDomains, timeDomainsDoc, func(pass *analysis.Pass, file *ast.File) {
		ast.Inspect(file, func(node ast.Node) bool {
			if left, right, ok := combinedTimestamps(node); ok {
				settings.checkDomains(pass, node, left, right)
			}
			return true
		})
	})
}

// combinedTimestamps returns the two operands of a node that combines two
// timestamps: a mixing binary operator, or a time.Time comparison method
// with one argument.
func combinedTimestamps(node ast.Node) (ast.Expr, ast.Expr, bool) {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		return node.X, node.Y, slices.Contains(mixingOperators(), node.Op)
	case *ast.CallExpr:
		selector, ok := node.Fun.(*ast.SelectorExpr)
		if !ok || len(node.Args) != 1 || !slices.Contains(comparisonMethods(), selector.Sel.Name) {
			return nil, nil, false
		}
		return selector.X, node.Args[0], true
	}
	return nil, nil, false
}

// checkDomains reports a node whose operands come from different clocks.
func (s timeSettings) checkDomains(pass *analysis.Pass, node ast.Node, left, right ast.Expr) {
	first, second := domainOf(pass.TypesInfo, left, s), domainOf(pass.TypesInfo, right, s)
	if first != unknownDomain && second != unknownDomain && first != second {
		pass.Reportf(node.Pos(), "combines a %s timestamp with a %s one without converting", first, second)
	}
}

// mentions reports whether node uses the identifier name.
func mentions(node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		found = found || ok && ident.Name == name
		return !found
	})
	return found
}

// functionBodies calls visit with the body of each function declaration.
func functionBodies(file *ast.File, visit func(body *ast.BlockStmt)) {
	for _, decl := range file.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok && function.Body != nil {
			visit(function.Body)
		}
	}
}

// shardAddTasksDoc documents shard-addtasks-converted.
const shardAddTasksDoc = "ShardContext.AddTasks needs an explicit logical-to-physical conversion\n\n" +
	"Flags a call to the settings.addTasks method on a value of one of " +
	"settings.physicalTypes inside a function declaration that uses a field or " +
	"method of one of settings.logicalTypes, the only source of logical " +
	"timestamps, and never mentions settings.offset. MutableState.AddTasks " +
	"converts by itself and is not flagged. A call is not flagged when every " +
	"task argument provably carries no logical time: a map literal keyed only by " +
	"settings.immediateCategories, whose tasks the shard stamps itself, or a call " +
	"to one of settings.convertedTasks on a logical type, whose tasks its own " +
	"task-adding method already converted. A task argument is the " +
	"settings.tasksField of a struct literal argument, or the argument itself; a " +
	"context.Context argument carries no tasks and is not one."

// shardAddTasks flags AddTasks on a physical type in a function that uses
// logical time and never uses the offset.
func shardAddTasks(settings timeSettings) *analysis.Analyzer {
	return analyzer(idShardAddTasks, shardAddTasksDoc, func(pass *analysis.Pass, file *ast.File) {
		functionBodies(file, func(body *ast.BlockStmt) {
			if mentions(body, settings.Offset) || !settings.usesLogical(pass.TypesInfo, body) {
				return
			}
			ast.Inspect(body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					settings.checkAddTasks(pass, call)
				}
				return true
			})
		})
	})
}

// usesLogical reports whether node uses a field or method of a logical
// type.
func (s timeSettings) usesLogical(info *types.Info, node ast.Node) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok && s.isLogical(info, selector.X) {
			found = true
		}
		return !found
	})
	return found
}

// isLogical reports whether expr's type is one of the logical types.
func (s timeSettings) isLogical(info *types.Info, expr ast.Expr) bool {
	return slices.Contains(s.LogicalTypes, typeName(info.TypeOf(expr)))
}

// checkAddTasks reports a call to the task-adding method of a physical type
// whose tasks may carry logical time.
func (s timeSettings) checkAddTasks(pass *analysis.Pass, call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != s.AddTasks {
		return
	}
	receiver := typeName(pass.TypesInfo.TypeOf(selector.X))
	if slices.Contains(s.PhysicalTypes, receiver) && !s.carriesNoLogical(pass.TypesInfo, call) {
		pass.Reportf(call.Pos(), "%s on %s needs the task times converted with %s", s.AddTasks, receiver, s.Offset)
	}
}

// carriesNoLogical reports whether the call has task arguments and each
// provably carries no logical time.
func (s timeSettings) carriesNoLogical(info *types.Info, call *ast.CallExpr) bool {
	tasks := s.taskArguments(info, call.Args)
	return len(tasks) > 0 && !slices.ContainsFunc(tasks, func(expr ast.Expr) bool { return !s.withoutLogical(info, expr) })
}

// taskArguments returns the expressions holding the tasks of a call's
// arguments: the tasks field of a struct literal, or the argument itself.
func (s timeSettings) taskArguments(info *types.Info, args []ast.Expr) []ast.Expr {
	var tasks []ast.Expr
	for _, arg := range args {
		if isContext(info.TypeOf(arg)) {
			continue
		}
		literal, ok := compositeLiteral(arg)
		if !ok {
			tasks = append(tasks, arg)
			continue
		}
		if _, isStruct := info.TypeOf(literal).Underlying().(*types.Struct); !isStruct {
			tasks = append(tasks, arg)
			continue
		}
		for _, element := range literal.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok && isIdent(pair.Key, s.TasksField) {
				tasks = append(tasks, pair.Value)
			}
		}
	}
	return tasks
}

// isContext reports whether t is context.Context, which carries no tasks.
func isContext(t types.Type) bool {
	return syntax.Qualified{Package: "context", Name: "Context"}.Named(t)
}

// compositeLiteral returns the composite literal expr is or points to.
func compositeLiteral(expr ast.Expr) (*ast.CompositeLit, bool) {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = unary.X
	}
	literal, ok := expr.(*ast.CompositeLit)
	return literal, ok
}

// withoutLogical reports whether a task expression provably carries no
// logical time: a map literal keyed only by immediate categories, or a call
// to a converted-tasks method of a logical type.
func (s timeSettings) withoutLogical(info *types.Info, expr ast.Expr) bool {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
		selector, isSelector := call.Fun.(*ast.SelectorExpr)
		return isSelector && slices.Contains(s.ConvertedTasks, selector.Sel.Name) && s.isLogical(info, selector.X)
	}
	literal, ok := compositeLiteral(expr)
	if !ok {
		return false
	}
	if _, isMap := info.TypeOf(literal).Underlying().(*types.Map); !isMap {
		return false
	}
	return !slices.ContainsFunc(literal.Elts, func(element ast.Expr) bool {
		pair, ok := element.(*ast.KeyValueExpr)
		return !ok || !slices.Contains(s.ImmediateCategories, lastName(pair.Key))
	})
}

// lastName returns the name an identifier or selector ends in, or "".
func lastName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	}
	return ""
}

// scopes calls visit with the body of each function declaration and each
// function literal. A function literal is its own scope, apart from the
// function around it.
func scopes(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil {
				visit(node.Body)
			}
		case *ast.FuncLit:
			visit(node.Body)
		}
		return true
	})
}

// units calls visit with each simple statement and each header expression
// of a compound statement in node, leaving out function literals, which are
// scopes of their own.
func units(node ast.Node, visit func(unit ast.Node)) {
	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt, *ast.ExprStmt, *ast.ReturnStmt, *ast.DeclStmt, *ast.SendStmt:
			visit(node)
			return false
		case *ast.IfStmt:
			visit(node.Cond)
		case *ast.ForStmt:
			if node.Cond != nil {
				visit(node.Cond)
			}
		case *ast.SwitchStmt:
			if node.Tag != nil {
				visit(node.Tag)
			}
		}
		return true
	})
}

// applications returns the identifiers named name that node uses as an
// operand of +, -, += or -=, or negates, outside function literals: the
// places that apply an offset to a timestamp. Setting, storing or reading
// the offset is not applying it.
func applications(node ast.Node, name string) []*ast.Ident {
	finder := applicationFinder{name: name}
	finder.walk(node)
	return finder.found
}

// applicationFinder collects the applications of an offset.
type applicationFinder struct {
	name  string
	found []*ast.Ident
}

// walk collects the applications in node.
func (f *applicationFinder) walk(node ast.Node) {
	ast.Inspect(node, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		operands, ok := appliedOperands(node)
		if !ok {
			return true
		}
		for _, operand := range operands {
			f.collect(operand)
		}
		return false
	})
}

// collect collects the uses of the offset in an operand that applies its
// value.
func (f *applicationFinder) collect(operand ast.Node) {
	ast.Inspect(operand, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if ident, ok := node.(*ast.Ident); ok && ident.Name == f.name {
			f.found = append(f.found, ident)
		}
		return true
	})
}

// appliedOperands returns the operands whose values node adds, subtracts
// or negates, and reports whether node is such an operation.
func appliedOperands(node ast.Node) ([]ast.Expr, bool) {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		return []ast.Expr{node.X, node.Y}, node.Op == token.ADD || node.Op == token.SUB
	case *ast.UnaryExpr:
		return []ast.Expr{node.X}, node.Op == token.SUB
	case *ast.AssignStmt:
		return node.Rhs, node.Tok == token.ADD_ASSIGN || node.Tok == token.SUB_ASSIGN
	}
	return nil, false
}

// skippedOnceDoc documents skipped-duration-once.
const skippedOnceDoc = "subtract AccumulatedSkippedDuration exactly once per value\n\n" +
	"The offset is applied where settings.offset is an operand of +, -, += or " +
	"-=, or is negated, as in t.Add(-offset). Within a function, flags a " +
	"statement or header expression that applies it twice, and an assignment " +
	"that applies it to a variable that an earlier assignment in the function " +
	"already adjusted with it. Setting the offset, storing it in a field or " +
	"reading it is not applying it. Function literals are functions of their " +
	"own. Adjustments through different variables are not tracked."

// skippedOnce flags subtracting the offset twice from one value.
func skippedOnce(settings timeSettings) *analysis.Analyzer {
	return analyzer(idSkippedOnce, skippedOnceDoc, func(pass *analysis.Pass, file *ast.File) {
		scopes(file, func(body *ast.BlockStmt) {
			adjusted := map[string]bool{}
			units(body, func(unit ast.Node) {
				settings.checkSkipped(pass, unit, adjusted)
			})
		})
	})
}

// checkSkipped reports a unit that applies the offset twice, and an
// assignment applying it to a variable in adjusted, the variables the
// function already adjusted. It adds the unit's targets to adjusted.
func (s timeSettings) checkSkipped(pass *analysis.Pass, unit ast.Node, adjusted map[string]bool) {
	found := applications(unit, s.Offset)
	if len(found) > 1 {
		pass.Reportf(found[1].Pos(), "%s is applied twice in one expression", s.Offset)
	}
	assign, ok := unit.(*ast.AssignStmt)
	if !ok || len(found) == 0 {
		return
	}
	for _, target := range assign.Lhs {
		ident, ok := target.(*ast.Ident)
		if !ok || isBlank(ident) {
			continue
		}
		if adjusted[ident.Name] {
			pass.Reportf(ident.Pos(), "%s already had %s applied", ident.Name, s.Offset)
		}
		adjusted[ident.Name] = true
	}
}

// historicalOffsetDoc documents historical-offset.
const historicalOffsetDoc = "convert a historical timestamp with the offset recorded at that time\n\n" +
	"Flags a statement or header expression that both uses one of " +
	"settings.historicalFields (or its Get-prefixed getter) and calls " +
	"settings.offset, which returns the current offset. Function literals are " +
	"checked as functions of their own."

// historicalOffset flags historical timestamps converted with the current
// offset.
func historicalOffset(settings timeSettings) *analysis.Analyzer {
	return analyzer(idHistoricalOffset, historicalOffsetDoc, func(pass *analysis.Pass, file *ast.File) {
		scopes(file, func(body *ast.BlockStmt) {
			units(body, func(unit ast.Node) {
				historical, callsOffset := settings.historicalUses(unit)
				if !callsOffset {
					return
				}
				for _, field := range historical {
					pass.Reportf(field.Pos(), "%s is historical; convert it with the offset recorded when it was set, not the current %s",
						field.Name, settings.Offset)
				}
			})
		})
	})
}

// historicalUses returns the historical fields a unit uses, and reports
// whether it calls the current offset.
func (s timeSettings) historicalUses(unit ast.Node) ([]*ast.Ident, bool) {
	callsOffset := false
	var historical []*ast.Ident
	ast.Inspect(unit, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			callsOffset = callsOffset || syntax.CalleeName(node) == s.Offset
		case *ast.SelectorExpr:
			if isHistorical(node.Sel.Name, s.HistoricalFields) {
				historical = append(historical, node.Sel)
			}
		}
		return true
	})
	return historical, callsOffset
}

// isHistorical reports whether name is one of the fields or its getter.
func isHistorical(name string, fields []string) bool {
	return slices.ContainsFunc(fields, func(field string) bool { return name == field || name == "Get"+field })
}
