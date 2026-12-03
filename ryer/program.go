package ryer

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// The functions main may call besides run and local function values.
func mainCallees() []qualified {
	return []qualified{
		{Package: osPath, Name: "Exit"},
		{Package: signalPath, Name: "NotifyContext"},
		{Package: contextPath, Name: "Background"},
		{Package: fmtPath, Name: "Fprint"},
		{Package: fmtPath, Name: "Fprintf"},
		{Package: fmtPath, Name: "Fprintln"},
	}
}

func checkMainCallsRun(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != mainName {
		return
	}
	mainDecl, ok := findFunc(pass, mainName)
	if !ok {
		return
	}
	runDecl, ok := findFunc(pass, runName)
	if !ok {
		if delegatesProgram(pass, mainDecl) {
			return
		}
		pass.Reportf(mainDecl.Name.Pos(),
			"main should only call %s(ctx, args, getenv, stdin, stdout, stderr); define %s", runName, runName)
		return
	}
	checkRunSignature(pass, runDecl)
	checkMainBody(pass, mainDecl, pass.TypesInfo.Defs[runDecl.Name])
}

// delegatesProgram reports whether func main hands the whole program to
// another package: it has no function literals and no loop, switch, select,
// go or defer statement, and of its calls, those main may make anyway
// aside, exactly one is a package-level function and the rest are methods,
// all declared outside the standard library and the main package, and
// they pass nothing but os.Args or an index or slice of it. That function
// (with the methods of what it returns) is then the program's run: test
// code can already call it to execute the program, and a run in package
// main would only forward to it.
//
// This is deliberately not syntax.ProgramFacts' judgement, which asks
// whether a package is main in all but name and so needs one call to be the
// whole of main's work outside the standard library. Here the question is
// whether main still holds logic a run would move into tested code: methods
// on what the function returns are part of the delegated program, any
// other standard library call or control flow is logic main keeps.
func delegatesProgram(pass *analysis.Pass, mainDecl *ast.FuncDecl) bool {
	functions, logic := 0, false
	ast.Inspect(mainDecl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
			*ast.SelectStmt, *ast.GoStmt, *ast.DeferStmt:
			logic = true
		case *ast.CallExpr:
			callee := typeutil.Callee(pass.TypesInfo, node)
			if callee != nil && allowedInMain(callee, nil) {
				return true
			}
			fn, ok := callee.(*types.Func)
			if !ok || fn.Pkg() == nil || fn.Pkg() == pass.Pkg || syntax.StandardLibrary(fn.Pkg().Path()) ||
				slices.ContainsFunc(node.Args, func(arg ast.Expr) bool { return !syntax.CommandLine(pass.TypesInfo, arg) }) {
				logic = true
				return true
			}
			if fn.Signature().Recv() == nil {
				functions++
			}
		}
		return true
	})
	return !logic && functions == 1
}

func checkRunSignature(pass *analysis.Pass, runDecl *ast.FuncDecl) {
	params := fieldTypes(pass, runDecl.Type.Params)
	results := fieldTypes(pass, runDecl.Type.Results)
	contextFirst := len(params) > 0 && contextType().Named(params[0])
	if contextFirst && len(results) == 1 && isStatus(results[0]) {
		return
	}
	pass.Reportf(runDecl.Name.Pos(),
		"%s should take a context.Context first and return an error or an int exit status", runDecl.Name.Name)
}

// isStatus reports whether t is error or int.
func isStatus(t types.Type) bool {
	return types.Identical(t, errorType()) || types.Identical(t, types.Typ[types.Int])
}

func checkMainBody(pass *analysis.Pass, mainDecl *ast.FuncDecl, run types.Object) {
	calledRun, exits := false, false
	exit := qualified{Package: osPath, Name: "Exit"}
	ast.Inspect(mainDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		callee := typeutil.Callee(pass.TypesInfo, call)
		calledRun = calledRun || callee == run
		exits = exits || exit.PackageLevel(callee)
		if !allowedInMain(callee, run) {
			pass.Reportf(call.Pos(), "main should only set up the context, call %s and exit; move %s into %s",
				run.Name(), types.ExprString(call.Fun), run.Name())
		}
		return true
	})
	if !calledRun {
		pass.Reportf(mainDecl.Name.Pos(), "main never calls %s", run.Name())
	}
	if !exits {
		pass.Reportf(mainDecl.Name.Pos(), "main should call os.Exit so that a failure gives a non-zero status")
	}
}

func allowedInMain(callee, run types.Object) bool {
	if callee == run {
		return true
	}
	if _, local := callee.(*types.Var); local {
		return true
	}
	for _, allowed := range mainCallees() {
		if allowed.PackageLevel(callee) {
			return true
		}
	}
	return false
}

func checkNotifyContext(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != mainName {
		return
	}
	notify := qualified{Package: signalPath, Name: "Notify"}
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && called(notify, pass, call) {
				pass.Reportf(call.Pos(), "use signal.NotifyContext so that termination cancels the context run receives")
			}
			return true
		})
	}
	mainDecl, ok := findFunc(pass, mainName)
	if !ok || !hasWorkToCancel(pass) {
		return
	}
	if callsNotifyContext(pass, mainDecl) {
		return
	}
	if runDecl, ok := findFunc(pass, runName); ok && callsNotifyContext(pass, runDecl) {
		return
	}
	pass.Reportf(mainDecl.Name.Pos(), "handle termination with signal.NotifyContext in main or %s", runName)
}

// servers are the net and net/http functions and methods that listen or
// serve until stopped.
func servers() []qualified {
	return []qualified{
		{Package: "net", Name: "Listen"},
		{Package: "net", Name: "ListenPacket"},
		{Package: netHTTP, Name: "ListenAndServe"},
		{Package: netHTTP, Name: "ListenAndServeTLS"},
		{Package: netHTTP, Name: "Serve"},
		{Package: netHTTP, Name: "ServeTLS"},
	}
}

// hasWorkToCancel reports whether the program has work that termination
// should cancel: a value of type context.Context, or a call that listens or
// serves. A program with neither, such as a code generator that runs to
// completion, has nothing for signal.NotifyContext to cancel, and the
// default handling of SIGINT already ends it.
func hasWorkToCancel(pass *analysis.Pass) bool {
	found := false
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if found {
			break
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok {
				found = contextType().Named(pass.TypesInfo.TypeOf(expr))
			}
			if call, ok := n.(*ast.CallExpr); ok && !found {
				callee := typeutil.Callee(pass.TypesInfo, call)
				found = slices.ContainsFunc(servers(), func(server qualified) bool { return server.Is(callee) })
			}
			return !found
		})
	}
	return found
}

func checkTestThroughRun(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != mainName {
		return
	}
	runDecl, ok := findFunc(pass, runName)
	if !ok {
		return
	}
	run := pass.TypesInfo.Defs[runDecl.Name]
	sources := syntax.Handwritten(pass.Files)
	tests := make([]*ast.File, 0, len(sources))
	for _, file := range sources {
		if syntax.IsTest(pass.Fset, file) {
			tests = append(tests, file)
		}
	}
	if len(tests) == 0 {
		if !hasTestFiles(filepath.Dir(pass.Fset.Position(runDecl.Pos()).Filename)) {
			pass.Reportf(runDecl.Name.Pos(), "no test drives the program through %s", runName)
		}
		return
	}
	for _, file := range tests {
		if refersTo(pass, file, run) {
			return
		}
	}
	pass.Reportf(tests[0].Package, "no test calls %s; drive the program through it end to end", runName)
}

// hasTestFiles reports whether dir holds a Go test file. The tests of a
// package are analyzed in a separate pass, which reports on them instead.
func hasTestFiles(dir string) bool {
	// Glob fails only on a malformed pattern, so with no matches the
	// answer is no.
	matches, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	return len(matches) > 0
}

func refersTo(pass *analysis.Pass, node ast.Node, obj types.Object) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == obj {
			found = true
		}
		return !found
	})
	return found
}
