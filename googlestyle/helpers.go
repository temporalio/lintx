package googlestyle

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/temporalio/lintx/internal/syntax"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Import paths the rules look for.
const (
	testingPath = "testing"
	fmtPath     = "fmt"
	errorsPath  = "errors"
)

// testFileSuffix ends the name of every test file.
const testFileSuffix = "_test.go"

// isConstructorName reports whether a function name starts with New or new,
// as constructors' names do.
func isConstructorName(name string) bool {
	return strings.HasPrefix(name, "New") || strings.HasPrefix(name, newBuiltin)
}

// calleeFunc returns the function or method a call statically calls, or nil.
func calleeFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// isPackageFunc reports whether fn is the package-level function path.name.
func isPackageFunc(fn *types.Func, path, name string) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == path && fn.Name() == name && fn.Signature().Recv() == nil
}

// panicBuiltin is the name of the built-in function panic.
const panicBuiltin = "panic"

// newBuiltin is the name of the built-in function new.
const newBuiltin = "new"

// isBuiltinCall reports whether the call calls the named builtin.
func isBuiltinCall(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if ident == nil {
		return false
	}
	builtin, _ := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return builtin != nil && builtin.Name() == name
}

// stringLiteral returns the value of a string literal.
func stringLiteral(expr ast.Expr) (string, bool) {
	lit, _ := expr.(*ast.BasicLit)
	if lit == nil || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

// isTestingType reports whether t is *testing.T, *testing.B, *testing.F or
// testing.TB.
func isTestingType(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, _ := t.(*types.Named)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != testingPath {
		return false
	}
	switch named.Obj().Name() {
	case "T", "B", "F", "TB":
		return true
	}
	return false
}

// testingMethodCall returns the method name when the call is a method call
// on a value of a testing type.
func testingMethodCall(pass *analysis.Pass, call *ast.CallExpr) string {
	selector, _ := call.Fun.(*ast.SelectorExpr)
	if selector == nil || !isTestingType(pass.TypesInfo.TypeOf(selector.X)) {
		return ""
	}
	return selector.Sel.Name
}

// isFatal reports whether a testing method stops the test.
func isFatal(method string) bool {
	switch method {
	case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
		return true
	}
	return false
}

// words splits an identifier into lower-case words at underscores and case
// changes, keeping acronyms together: "requestTTLSecs" gives "request",
// "ttl", "secs".
func words(name string) []string {
	var result []string
	var current []rune
	runes := []rune(name)
	flush := func() {
		if len(current) > 0 {
			result = append(result, strings.ToLower(string(current)))
			current = nil
		}
	}
	for i, r := range runes {
		if r == '_' {
			flush()
			continue
		}
		if unicode.IsUpper(r) && i > 0 && startsWord(runes, i) {
			flush()
		}
		current = append(current, r)
	}
	flush()
	return result
}

// startsWord reports whether the upper-case rune at i starts a new word: it
// follows a lower-case letter or digit, or it ends an acronym that a
// lower-case letter continues.
func startsWord(runes []rune, i int) bool {
	previous := runes[i-1]
	if !unicode.IsUpper(previous) && previous != '_' {
		return true
	}
	return i+1 < len(runes) && unicode.IsLower(runes[i+1])
}

// inspectShallow walks the node without entering function literals.
func inspectShallow(node ast.Node, visit func(ast.Node) bool) {
	ast.Inspect(node, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		return visit(n)
	})
}

// packageTypes returns the defined types declared at package level in pkg
// and in the packages it imports directly.
func packageTypes(pkg *types.Package) []*types.Named {
	var named []*types.Named
	for _, declaring := range append([]*types.Package{pkg}, pkg.Imports()...) {
		for _, name := range declaring.Scope().Names() {
			if typeName, ok := declaring.Scope().Lookup(name).(*types.TypeName); ok && !typeName.IsAlias() {
				if defined, ok := typeName.Type().(*types.Named); ok {
					named = append(named, defined)
				}
			}
		}
	}
	return named
}

// interfaceScope maps a method name to the interfaces declared at package
// level in a package and its direct imports that have a method of that
// name, generic ones included.
type interfaceScope map[string][]*types.Named

// newInterfaceScope collects the interfaces of the package and its direct
// imports.
func newInterfaceScope(pkg *types.Package) interfaceScope {
	scope := interfaceScope{}
	for _, named := range packageTypes(pkg) {
		iface, ok := named.Underlying().(*types.Interface)
		if !ok {
			continue
		}
		for method := range iface.Methods() {
			scope[method.Name()] = append(scope[method.Name()], named)
		}
	}
	return scope
}

// implements reports whether the concrete method implements a method of the
// same name of an interface in scope: its receiver type, or a pointer to it,
// implements the interface.
func (s interfaceScope) implements(method *types.Func) bool {
	recv := method.Signature().Recv()
	if recv == nil {
		return false
	}
	receiver := types.NewPointer(syntax.NamedOf(recv.Type()))
	return slices.ContainsFunc(s[method.Name()], func(iface *types.Named) bool {
		return implementsNamed(receiver, iface)
	})
}

// implementsNamed reports whether t implements the interface type iface.
// When iface or t is generic, its instantiation is unknown, so t implements
// iface when it has each of iface's methods with the same number of
// parameters and results and the same variadic form.
func implementsNamed(t types.Type, iface *types.Named) bool {
	underlying, ok := iface.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	if iface.TypeParams().Len() == 0 && !isGeneric(t) {
		return types.Implements(t, underlying)
	}
	for method := range underlying.Methods() {
		found, _, _ := types.LookupFieldOrMethod(t, true, method.Pkg(), method.Name())
		fn, ok := found.(*types.Func)
		if !ok || !sameShape(fn.Signature(), method.Signature()) {
			return false
		}
	}
	return underlying.NumMethods() > 0
}

// isGeneric reports whether t, or the type it points to, is a generic type
// or an instance of one.
func isGeneric(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && (named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0)
}

// sameShape reports whether two signatures have the same number of
// parameters and results and the same variadic form.
func sameShape(a, b *types.Signature) bool {
	return a.Params().Len() == b.Params().Len() && a.Results().Len() == b.Results().Len() && a.Variadic() == b.Variadic()
}
