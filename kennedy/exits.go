package kennedy

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const (
	mainName     = "main"
	testMainName = "TestMain"
	exitName     = "Exit"
	fatalPrefix  = "Fatal"
)

// exits reports whether fn ends the program: os.Exit, syscall.Exit, or a
// Fatal function or method of a logging package or logger type.
func exits(fn *types.Func) bool {
	if fn.Pkg() != nil && fn.Name() == exitName && (fn.Pkg().Path() == "os" || fn.Pkg().Path() == "syscall") {
		return true
	}
	return strings.HasPrefix(fn.Name(), fatalPrefix) && isLogger(fn, defaultLogging())
}

// mayExit reports whether a call inside decl is allowed to end the program.
func mayExit(pass *analysis.Pass, file *ast.File, decl *ast.FuncDecl) bool {
	if decl.Recv != nil {
		return false
	}
	if decl.Name.Name == testMainName && syntax.IsTest(pass.Fset, file) {
		return true
	}
	return decl.Name.Name == mainName && pass.Pkg.Name() == mainName
}

func newOnlyMainExits() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(onlyMainExitsID),
		Doc: syntax.Cite("only func main shuts the program down\n\n"+
			"Flags calls of os.Exit, syscall.Exit, and functions or methods whose name starts with "+
			"Fatal that belong to a logging package or a type whose name contains \"logger\", "+
			"except inside func main of package main and inside TestMain in test files, including "+
			"function literals there. Calls outside function bodies are not checked.", catalog(), onlyMainExitsID),
		Run: runOnlyMainExits,
	}
}

func runOnlyMainExits(pass *analysis.Pass) (any, error) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Body != nil && !mayExit(pass, file, fn) {
				reportExits(pass, fn.Body)
			}
		}
	}
	return nil, nil
}

// reportExits reports the calls in body that end the program.
func reportExits(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if target := callee(pass, call); target != nil && exits(target) {
			pass.Reportf(call.Pos(), "%s shuts the program down; only func main may do that", target.FullName())
		}
		return true
	})
}
