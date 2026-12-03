package googlestyle

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode"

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
