package kennedy

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

const (
	mainName      = "main"
	initName      = "init"
	testMainName  = "TestMain"
	examplePrefix = "Example"
	exitName      = "Exit"
	fatalPrefix   = "Fatal"
)

// exitSettings configures only-main-exits.
type exitSettings struct {
	// Logging lists the import paths, and path prefixes, of logging
	// packages, whose Fatal functions end the program.
	Logging []string `json:"logging"`
}

// exits reports whether fn ends the program: os.Exit, syscall.Exit, or a
// Fatal function or method of a logging package or logger type.
func exits(pass *analysis.Pass, fn *types.Func, logging []string) bool {
	if fn == nil {
		return false
	}
	if fn.Pkg() != nil && fn.Name() == exitName && (fn.Pkg().Path() == "os" || fn.Pkg().Path() == "syscall") {
		return true
	}
	if !strings.HasPrefix(fn.Name(), fatalPrefix) {
		return false
	}
	return matchesPackage(packagePathOf(pass, fn), logging) || isLogger(fn, logging)
}

// mayExit reports whether a call inside decl is allowed to end the program:
// func main of package main, func init, and, in test files, TestMain and
// examples.
func mayExit(pass *analysis.Pass, file *ast.File, decl *ast.FuncDecl) bool {
	if decl.Recv != nil {
		return false
	}
	name := decl.Name.Name
	switch {
	case name == initName:
		return true
	case syntax.IsTest(pass.Fset, file):
		return name == testMainName || isExample(decl)
	}
	return name == mainName && pass.Pkg.Name() == mainName
}

// isExample reports whether decl is a testable example, as go test reads
// one: Example, or Example followed by anything but a lower-case letter,
// with no parameters.
func isExample(decl *ast.FuncDecl) bool {
	rest, ok := strings.CutPrefix(decl.Name.Name, examplePrefix)
	if !ok || decl.Type.Params.NumFields() > 0 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(first)
}

func newOnlyMainExits() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(onlyMainExitsID),
		Doc: syntax.Cite("only func main shuts the program down\n\n"+
			"Flags calls of os.Exit, syscall.Exit, and functions or methods whose name starts with "+
			"Fatal that belong to a logging package of the \"logging\" setting (as for "+
			"foundation-no-logging) or to a type whose name contains \"logger\". Not flagged: calls "+
			"inside func main of package main, func init, and, in test files, TestMain and testable "+
			"examples, including function literals there, or a call from a recognized Fatal method whose sole statement "+
			"forwards to another recognized Fatal method on a logger field or parameter. "+
			"Kennedy names only main; init, TestMain and "+
			"examples are exempt as revive's deep-exit exempts them, whose suppression comments the rule "+
			"honours: init runs before main as part of starting the program, and go test runs TestMain "+
			"and examples as a program's main. Calls outside function bodies are not checked.", catalog(), onlyMainExitsID),
	}
	configured := setting.Plain(analyzer, exitSettings{Logging: defaultLogging()})
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings exitSettings) {
		for _, file := range syntax.Handwritten(pass.Files) {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Body != nil && !mayExit(pass, file, fn) {
					reportExits(pass, fn.Body, settings.Logging, forwardedFatal(pass, fn, settings.Logging))
				}
			}
		}
	})
	return analyzer
}

func forwardedFatal(pass *analysis.Pass, fn *ast.FuncDecl, logging []string) *ast.CallExpr {
	if fn.Recv == nil || !strings.HasPrefix(fn.Name.Name, fatalPrefix) || len(fn.Body.List) != 1 {
		return nil
	}
	wrapper, _ := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !exits(pass, wrapper, logging) {
		return nil
	}
	statement, _ := fn.Body.List[0].(*ast.ExprStmt)
	if statement == nil {
		return nil
	}
	call, _ := ast.Unparen(statement.X).(*ast.CallExpr)
	if call == nil {
		return nil
	}
	selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selector == nil || !strings.HasPrefix(selector.Sel.Name, fatalPrefix) {
		return nil
	}
	selection := pass.TypesInfo.Selections[selector]
	if selection == nil || selection.Kind() != types.MethodVal || !exits(pass, callee(pass, call), logging) {
		return nil
	}
	sig := wrapper.Signature()
	receiver := ast.Unparen(selector.X)
	for {
		field, ok := receiver.(*ast.SelectorExpr)
		if !ok {
			break
		}
		selection := pass.TypesInfo.Selections[field]
		if selection == nil || selection.Kind() != types.FieldVal {
			return nil
		}
		receiver = ast.Unparen(field.X)
	}
	if ident, ok := receiver.(*ast.Ident); ok {
		object := pass.TypesInfo.Uses[ident]
		if _, field := ast.Unparen(selector.X).(*ast.SelectorExpr); field && object == sig.Recv() {
			return call
		}
		for param := range sig.Params().Variables() {
			if object == param {
				return call
			}
		}
	}
	return nil
}

// reportExits reports the calls in body that end the program.
func reportExits(pass *analysis.Pass, body *ast.BlockStmt, logging []string, forwarding *ast.CallExpr) {
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || call == forwarding {
			return true
		}
		target := callee(pass, call)
		if exits(pass, target, logging) {
			pass.Reportf(call.Pos(), "%s shuts the program down; only func main may do that", target.FullName())
		}
		return true
	})
}

// packagePathOf returns the path of fn's package relative to the module,
// as the logging list names the module's own packages, or "".
func packagePathOf(pass *analysis.Pass, fn *types.Func) string {
	if fn.Pkg() == nil {
		return ""
	}
	return relativePackage(pass, fn.Pkg().Path())
}
