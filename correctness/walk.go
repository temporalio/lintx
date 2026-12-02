package correctness

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// testFileSuffix marks a test file.
const testFileSuffix = "_test.go"

// dot separates a package path from a name, and a type name from a method.
const dot = "."

// errorMethod is the method of the error interface.
const errorMethod = "Error"

// visit calls inspect for every node of every file that is not generated,
// with the nodes enclosing it, outermost first.
func visit(pass *analysis.Pass, inspect func(node ast.Node, stack []ast.Node)) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		inspectWithStack(file, inspect)
	}
}

// inspectWithStack calls inspect for every node under root, including
// root, with the nodes from root down that enclose it, outermost first.
func inspectWithStack(root ast.Node, inspect func(node ast.Node, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		inspect(node, stack)
		stack = append(stack, node)
		return true
	})
}

// visitProduction is visit restricted to files that are not tests.
func visitProduction(pass *analysis.Pass, inspect func(node ast.Node, stack []ast.Node)) {
	visit(pass, func(node ast.Node, stack []ast.Node) {
		if !strings.HasSuffix(pass.Fset.Position(node.Pos()).Filename, testFileSuffix) {
			inspect(node, stack)
		}
	})
}

// parentOf returns the innermost enclosing node.
// It must not be called for a file node, which has none.
func parentOf(stack []ast.Node) ast.Node {
	return stack[len(stack)-1]
}

// isNamed reports whether typ is the named type pkgPath.name.
func isNamed(typ types.Type, qualified string) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path()+dot+named.Obj().Name() == qualified
}

// errorType returns the predeclared error type.
func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

// isError reports whether typ is the predeclared error type.
func isError(typ types.Type) bool {
	return types.Identical(typ, errorType())
}

// implementsError reports whether values of typ are errors.
func implementsError(typ types.Type) bool {
	iface, _ := errorType().Underlying().(*types.Interface)
	return types.Implements(typ, iface)
}

// calledFunc returns the function or method a call statically calls, or nil.
func calledFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// funcPath returns "pkgpath.Name" for a package-level function and
// "pkgpath.Type.Name" for a method, or "" for nil.
func funcPath(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return fn.Pkg().Path() + dot + fn.Name()
	}
	typ := recv.Type()
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok {
		return fn.Pkg().Path() + dot + fn.Name()
	}
	return fn.Pkg().Path() + dot + named.Obj().Name() + dot + fn.Name()
}

// objectOf returns the object an identifier expression refers to. It
// reports false when expr is not an identifier or refers to nothing.
func objectOf(pass *analysis.Pass, expr ast.Expr) (types.Object, bool) {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil, false
	}
	obj := pass.TypesInfo.ObjectOf(ident)
	return obj, obj != nil
}

// refersTo reports whether expr is an identifier referring to one of objs.
func refersTo(pass *analysis.Pass, expr ast.Expr, objs ...types.Object) bool {
	obj, ok := objectOf(pass, expr)
	return ok && slices.Contains(objs, obj)
}

// isConstant reports whether expr is a constant expression.
func isConstant(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].Value != nil
}

// isNil reports whether expr is the predeclared nil.
func isNil(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].IsNil()
}
