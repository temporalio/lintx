package bourgon

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	mainPackage = "main"
	pathLog     = "log"
	pathSlog    = "log/slog"
	pathZap     = "go.uber.org/zap"
	pathHTTP    = "net/http"
	pathOS      = "os"
	// noLevel is the level of a call that is not a log call.
	noLevel = ""
)

// withoutTestSupport returns the files that are not test suites or helpers.
func withoutTestSupport(pass *analysis.Pass, files []*ast.File) []*ast.File {
	return slices.DeleteFunc(files, func(file *ast.File) bool { return supportsTests(pass, file) })
}

// callee returns the function or method a call invokes, if it is known
// statically or is an interface method.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// qualified describes a package-level function or variable by its package
// path and name.
type qualified struct {
	path string
	name string
}

// member returns the package-level function or variable a selector names.
func member(pass *analysis.Pass, sel *ast.SelectorExpr) (qualified, bool) {
	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return qualified{}, false
	}
	switch obj.(type) {
	case *types.Func, *types.Var:
		return qualified{path: obj.Pkg().Path(), name: obj.Name()}, true
	}
	return qualified{}, false
}

// inspectCalls calls visit for every call expression in the nodes.
func inspectCalls[N ast.Node](roots []N, visit func(call *ast.CallExpr)) {
	for _, file := range roots {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				visit(call)
			}
			return true
		})
	}
}

// hasPrefixAny reports whether s starts with any of the prefixes.
func hasPrefixAny(s string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(s, prefix) })
}

// calledIdent returns the identifier a call calls, or nil.
func calledIdent(call *ast.CallExpr) *ast.Ident {
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return ident
}
