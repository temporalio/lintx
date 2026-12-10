package ryer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"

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
		{Package: logPath, Name: "Fatal"},
		{Package: logPath, Name: "Fatalf"},
		{Package: logPath, Name: "Fatalln"},
	}
}

// exits are the functions that end the program with a status: os.Exit,
// and log.Fatal, log.Fatalf and log.Fatalln, which print and exit with
// status 1.
func exits() []qualified {
	return []qualified{
		{Package: osPath, Name: "Exit"},
		{Package: logPath, Name: "Fatal"},
		{Package: logPath, Name: "Fatalf"},
		{Package: logPath, Name: "Fatalln"},
	}
}

// isConversion reports whether the call expression is a type conversion
// such as int(code), which calls nothing.
func isConversion(pass *analysis.Pass, call *ast.CallExpr) bool {
	return pass.TypesInfo.Types[call.Fun].IsType()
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
			if isConversion(pass, node) {
				return true
			}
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
	calledRun, exited := false, false
	ast.Inspect(mainDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || isConversion(pass, call) {
			return true
		}
		callee := typeutil.Callee(pass.TypesInfo, call)
		calledRun = calledRun || callee == run
		exited = exited || slices.ContainsFunc(exits(), func(exit qualified) bool { return exit.PackageLevel(callee) })
		if !allowedInMain(callee, run) {
			pass.Reportf(call.Pos(), "main should only set up the context, call %s and exit; move %s into %s",
				run.Name(), types.ExprString(call.Fun), run.Name())
		}
		return true
	})
	if !calledRun {
		pass.Reportf(mainDecl.Name.Pos(), "main never calls %s", run.Name())
	}
	if !exited {
		pass.Reportf(mainDecl.Name.Pos(), "main should call os.Exit or log.Fatal so that a failure gives a non-zero status")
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
	mainDecl, ok := findFunc(pass, mainName)
	if !ok {
		return
	}
	runDecl, _ := findFunc(pass, runName)
	notify := qualified{Package: signalPath, Name: "Notify"}
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	handled := false
	for _, decl := range []*ast.FuncDecl{mainDecl, runDecl} {
		if decl == nil || decl.Body == nil {
			continue
		}
		manual := manualSignalContexts(pass, decl.Body, false)
		handled = handled || len(manual) > 0 || callsNotifyContext(pass, decl)
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if called(notify, pass, call) && !manual[call] {
				pass.Reportf(call.Pos(), "use signal.NotifyContext so that termination cancels the context run receives")
			}
			if body := bodies[typeutil.Callee(pass.TypesInfo, call)]; !handled && body != nil && body != decl.Body {
				handled = len(manualSignalContexts(pass, body, true)) > 0
			}
			return true
		})
	}
	if !handled && hasWorkToCancel(pass) {
		pass.Reportf(mainDecl.Name.Pos(), "handle termination with signal.NotifyContext in main or %s", runName)
	}
}

func manualSignalContexts(pass *analysis.Pass, body *ast.BlockStmt, returnsContext bool) map[*ast.CallExpr]bool {
	wired := map[*ast.CallExpr]bool{}
	registered := map[types.Object]*ast.CallExpr{}
	contexts := map[types.Object]types.Object{}
	active := map[types.Object]*ast.CallExpr{}
	for _, statement := range body.List {
		switch node := statement.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) != 2 || len(node.Rhs) != 1 || node.Tok != token.DEFINE {
				continue
			}
			call, _ := ast.Unparen(node.Rhs[0]).(*ast.CallExpr)
			if call != nil && (called(qualified{Package: contextPath, Name: "WithCancel"}, pass, call) ||
				called(qualified{Package: contextPath, Name: "WithCancelCause"}, pass, call)) {
				cancel, ctx := signalObject(pass, node.Lhs[1]), signalObject(pass, node.Lhs[0])
				if cancel != nil && ctx != nil {
					contexts[cancel] = ctx
				}
			}
		case *ast.ExprStmt:
			if call, ok := ast.Unparen(node.X).(*ast.CallExpr); ok && called(qualified{Package: signalPath, Name: "Notify"}, pass, call) {
				if channel := signalObject(pass, call.Args[0]); channel != nil {
					registered[channel] = call
				}
			}
		case *ast.GoStmt:
			if fn, ok := ast.Unparen(node.Call.Fun).(*ast.FuncLit); ok {
				for cancel, ctx := range contexts {
					if notify := cancelsOnSignal(pass, fn.Body.List, cancel, registered); notify != nil {
						active[ctx] = notify
						if !returnsContext {
							wired[notify] = true
						}
					}
				}
			}
		case *ast.ReturnStmt:
			for _, result := range node.Results {
				if notify := active[signalObject(pass, result)]; notify != nil {
					wired[notify] = true
				}
			}
		}
	}
	return wired
}

func cancelsOnSignal(pass *analysis.Pass, statements []ast.Stmt, cancel types.Object, registered map[types.Object]*ast.CallExpr) *ast.CallExpr {
	cancels := func(statement ast.Stmt) bool {
		expression, _ := statement.(*ast.ExprStmt)
		if expression == nil {
			return false
		}
		call, _ := ast.Unparen(expression.X).(*ast.CallExpr)
		return call != nil && signalObject(pass, call.Fun) == cancel
	}
	receives := func(statement ast.Stmt) *ast.CallExpr {
		var expr ast.Expr
		switch node := statement.(type) {
		case *ast.ExprStmt:
			expr = node.X
		case *ast.AssignStmt:
			if len(node.Rhs) == 1 {
				expr = node.Rhs[0]
			}
		}
		if recv, ok := ast.Unparen(expr).(*ast.UnaryExpr); ok && recv.Op == token.ARROW {
			return registered[signalObject(pass, recv.X)]
		}
		return nil
	}
	for i, statement := range statements {
		if notify := receives(statement); notify != nil && i+1 < len(statements) && cancels(statements[i+1]) {
			return notify
		}
		if selectStmt, ok := statement.(*ast.SelectStmt); ok {
			for _, branch := range selectStmt.Body.List {
				clause := branch.(*ast.CommClause)
				if notify := receives(clause.Comm); notify != nil && slices.ContainsFunc(clause.Body, cancels) {
					return notify
				}
			}
		}
	}
	return nil
}

func signalObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	ident, _ := ast.Unparen(expr).(*ast.Ident)
	return pass.TypesInfo.ObjectOf(ident)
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

// checkTestThroughRun decides from the pass's own files. A pass of package
// main without compiled tests is the package alone, which golangci-lint and
// go vet analyze only when the package has no test files in package main:
// when it has some, they analyze the package with those tests instead. Tests
// in an external package main_test cannot call run, since package main
// cannot be imported, so they leave the program untested through run. Test
// files the build excludes, such as integration tests behind a build tag,
// are in pass.IgnoredFiles and count when they are in package main and
// mention run.
func checkTestThroughRun(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != mainName {
		return
	}
	runDecl, ok := findFunc(pass, runName)
	if !ok {
		return
	}
	if mentionsInIgnoredTests(pass.IgnoredFiles, runName) {
		return
	}
	tests := syntax.Tests(pass.Fset, pass.Files)
	if len(tests) == 0 {
		pass.Reportf(runDecl.Name.Pos(), "no test in package main drives the program through %s", runName)
		return
	}
	run := pass.TypesInfo.Defs[runDecl.Name]
	for _, file := range tests {
		if refersTo(pass, file, run) {
			return
		}
	}
	pass.Reportf(tests[0].Package, "no test calls %s; drive the program through it end to end", runName)
}

// mentionsInIgnoredTests reports whether one of the files the build
// excludes is a test file in package main that mentions name. Such a file
// has no type information, so any identifier spelled name counts.
func mentionsInIgnoredTests(ignored []string, name string) bool {
	for _, filename := range ignored {
		if !strings.HasSuffix(filename, "_test.go") {
			continue
		}
		// The file is in the pass and so in the driver's cache key; one
		// that cannot be read or parsed tells nothing.
		source, err := os.ReadFile(filename)
		if err != nil {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filename, source, parser.SkipObjectResolution)
		if err != nil || file.Name.Name != mainName {
			continue
		}
		found := false
		ast.Inspect(file, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)
			found = found || ok && ident.Name == name && ident != file.Name
			return !found
		})
		if found {
			return true
		}
	}
	return false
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
