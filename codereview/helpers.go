package codereview

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// Names of the packages and identifiers the rules recognize.
const (
	contextPackage = "context"
	panicName      = "panic"
	mainPackage    = "main"
	// underscore is the blank identifier and the character Go names avoid.
	underscore = "_"
	// dot separates path elements and qualified names, and names a dot
	// import.
	dot = "."
	// space separates words.
	space = " "
	// fatalName and fatalfName are the testing methods that end a test.
	fatalName  = "Fatal"
	fatalfName = "Fatalf"
	// errorName is the method of the error interface and a testing method
	// that fails a test.
	errorName = "Error"
	// wantWord names the expected value in a test failure message.
	wantWord = "want"
)

// inspectSource calls visit for every node of every non-generated file.
func inspectSource(pass *analysis.Pass, visit func(node ast.Node) bool) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, visit)
	}
}

// isNamed reports whether t is the named type pkgPath.name.
func isNamed(t types.Type, pkgPath, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path() == pkgPath && named.Obj().Name() == name
}

func isContext(t types.Type) bool {
	return isNamed(t, contextPackage, "Context")
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

func isBool(t types.Type) bool {
	basic, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok && basic.Kind() == types.Bool
}

// calledFunc returns the function or method a call statically calls.
func calledFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	var ident *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return nil
	}
	function, _ := info.Uses[ident].(*types.Func)
	return function
}

// isFunc reports whether function is pkgPath.name, or a method of that name
// declared in pkgPath.
func isFunc(function *types.Func, pkgPath string, names ...string) bool {
	if function == nil || function.Pkg() == nil || function.Pkg().Path() != pkgPath {
		return false
	}
	for _, name := range names {
		if function.Name() == name {
			return true
		}
	}
	return false
}

func isPanicCall(info *types.Info, node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || ident.Name != panicName {
		return false
	}
	_, builtin := info.Uses[ident].(*types.Builtin)
	return builtin
}

// terminating returns what kind of statement ends a block, or "" when the
// block does not end in return, break, continue, goto or panic.
func terminating(info *types.Info, block *ast.BlockStmt) string {
	if len(block.List) == 0 {
		return ""
	}
	switch last := block.List[len(block.List)-1].(type) {
	case *ast.ReturnStmt:
		return "return"
	case *ast.BranchStmt:
		return last.Tok.String()
	case *ast.ExprStmt:
		if isPanicCall(info, last.X) {
			return panicName
		}
	}
	return ""
}

// receiverTypeName returns the name of a method's receiver base type.
func receiverTypeName(info *types.Info, decl *ast.FuncDecl) string {
	return receiverNamed(info, decl).Obj().Name()
}

// receiverNamed returns a method's receiver base type.
func receiverNamed(info *types.Info, decl *ast.FuncDecl) *types.Named {
	method, _ := info.Defs[decl.Name].(*types.Func)
	receiver := method.Signature().Recv().Type()
	if pointer, ok := receiver.(*types.Pointer); ok {
		receiver = pointer.Elem()
	}
	named, _ := types.Unalias(receiver).(*types.Named)
	return named
}

// funcBody is a function declaration or literal that has a body. A literal
// has no name.
type funcBody struct {
	name      string
	signature *ast.FuncType
	body      *ast.BlockStmt
}

// functionsWithBodies returns every function declaration and literal with a
// body in the non-generated files.
func functionsWithBodies(pass *analysis.Pass) []funcBody {
	var found []funcBody
	inspectSource(pass, func(node ast.Node) bool {
		switch function := node.(type) {
		case *ast.FuncDecl:
			if function.Body != nil {
				found = append(found, funcBody{name: function.Name.Name, signature: function.Type, body: function.Body})
			}
		case *ast.FuncLit:
			found = append(found, funcBody{signature: function.Type, body: function.Body})
		}
		return true
	})
	return found
}

// inspectBody calls visit for every node in body except those inside
// function literals.
func inspectBody(body ast.Node, visit func(node ast.Node)) {
	ast.Inspect(body, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if node != nil {
			visit(node)
		}
		return true
	})
}

// typeString formats t, leaving out the analyzed package's own path.
func typeString(pass *analysis.Pass, t types.Type) string {
	return types.TypeString(t, types.RelativeTo(pass.Pkg))
}

// identOf returns expr if it is an identifier, or nil.
func identOf(expr ast.Expr) *ast.Ident {
	ident, _ := expr.(*ast.Ident)
	return ident
}
