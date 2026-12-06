package bourgon

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// runsForever reports whether the body has a for loop with no condition.
func runsForever(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if loop, ok := node.(*ast.ForStmt); ok && loop.Cond == nil {
			found = true
		}
		return !found
	})
	return found
}

// signalsCompletion reports whether the body calls a Done method, closes a
// channel, sends on one, or decrements a sync/atomic counter or a
// sync.WaitGroup (Add with a negative constant), which a waiter can poll.
func signalsCompletion(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.SendStmt:
			found = true
		case *ast.CallExpr:
			found = found || isDoneOrClose(pass, node) || decrementsCounter(pass, node)
		}
		return !found
	})
	return found
}

func isDoneOrClose(pass *analysis.Pass, call *ast.CallExpr) bool {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fun.Sel.Name == "Done" && len(call.Args) == 0
	case *ast.Ident:
		_, builtin := pass.TypesInfo.Uses[fun].(*types.Builtin)
		return builtin && fun.Name == "close"
	}
	return false
}

func checkGoroutineWaited(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	handshakes := handshakeChannels(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			statement, ok := node.(*ast.GoStmt)
			if !ok {
				return true
			}
			body := syntax.GoroutineBody(pass.TypesInfo, bodies, statement)
			if body != nil && runsForever(body) && !signalsCompletion(pass, body) && !stopsOnHandshake(pass, body, handshakes) {
				pass.Reportf(statement.Pos(), "long-running goroutine never signals that it exited; nothing can wait for it")
			}
			return true
		})
	}
}

// decrementsCounter reports whether call is an Add function or method of
// sync/atomic, or WaitGroup.Add, whose last argument is a negative
// constant.
func decrementsCounter(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := callee(pass, call)
	if fn == nil || fn.Pkg() == nil || !strings.HasPrefix(fn.Name(), "Add") || len(call.Args) == 0 {
		return false
	}
	if path := fn.Pkg().Path(); path != "sync/atomic" && path != "sync" {
		return false
	}
	value := pass.TypesInfo.Types[call.Args[len(call.Args)-1]].Value
	return value != nil && constant.Sign(value) < 0
}

// channelVar returns the variable or struct field a channel expression
// names, or nil.
func channelVar(pass *analysis.Pass, expr ast.Expr) *types.Var {
	var name *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = expr
	case *ast.SelectorExpr:
		name = expr.Sel
	default:
		return nil
	}
	variable, _ := pass.TypesInfo.ObjectOf(name).(*types.Var)
	return variable
}

// isUnbufferedMake reports whether expr is a call of make for a channel
// with no buffer: no size argument, or a constant zero.
func isUnbufferedMake(pass *analysis.Pass, expr ast.Expr) (isMake, unbuffered bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false, false
	}
	builtin, ok := pass.TypesInfo.Uses[calledIdent(call)].(*types.Builtin)
	if !ok || builtin.Name() != "make" {
		return false, false
	}
	if _, ok := pass.TypesInfo.TypeOf(call).Underlying().(*types.Chan); !ok {
		return false, false
	}
	if len(call.Args) == 1 {
		return true, true
	}
	size := pass.TypesInfo.Types[call.Args[1]].Value
	return true, size != nil && constant.Sign(size) == 0
}

// handshakeChannels returns the channel variables and fields of the package
// that are made only unbuffered and that the package sends on. A send on
// such a channel completes only when a receiver takes the value: it is a
// rendezvous with the goroutine, not a fire-and-forget signal.
func handshakeChannels(pass *analysis.Pass) map[*types.Var]bool {
	made := map[*types.Var]bool{}
	buffered := map[*types.Var]bool{}
	sent := map[*types.Var]bool{}
	record := func(target, value ast.Expr) {
		isMake, unbuffered := isUnbufferedMake(pass, value)
		variable := channelVar(pass, target)
		if !isMake || variable == nil {
			return
		}
		made[variable] = true
		buffered[variable] = buffered[variable] || !unbuffered
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				for index, lhs := range node.Lhs {
					if len(node.Lhs) == len(node.Rhs) {
						record(lhs, node.Rhs[index])
					}
				}
			case *ast.KeyValueExpr:
				record(node.Key, node.Value)
			case *ast.SendStmt:
				if variable := channelVar(pass, node.Chan); variable != nil {
					sent[variable] = true
				}
			}
			return true
		})
	}
	handshakes := map[*types.Var]bool{}
	for variable := range made {
		if sent[variable] && !buffered[variable] {
			handshakes[variable] = true
		}
	}
	return handshakes
}

// stopsOnHandshake reports whether the goroutine body has a select case
// that receives from a handshake channel and does nothing but return. The
// stopper's send on that channel completes only once the goroutine has
// taken the value and is returning, so the send itself waits for the
// goroutine to exit.
func stopsOnHandshake(pass *analysis.Pass, body *ast.BlockStmt, handshakes map[*types.Var]bool) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		clause, ok := node.(*ast.CommClause)
		if found || !ok || len(clause.Body) != 1 {
			return !found
		}
		_, returns := clause.Body[0].(*ast.ReturnStmt)
		statement, isExpr := clause.Comm.(*ast.ExprStmt)
		if !returns || !isExpr {
			return true
		}
		receive, ok := ast.Unparen(statement.X).(*ast.UnaryExpr)
		found = ok && handshakes[channelVar(pass, receive.X)]
		return !found
	})
	return found
}
