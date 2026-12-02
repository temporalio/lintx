package syntax

import (
	"go/ast"
	"go/types"
	"strings"
)

// StandardLibrary reports whether an import path belongs to the standard
// library, whose first element has no dot.
func StandardLibrary(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// CommandLine reports whether expr is os.Args, or an index or slice of it.
func CommandLine(info *types.Info, expr ast.Expr) bool {
	switch inner := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		expr = inner.X
	case *ast.SliceExpr:
		expr = inner.X
	}
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	return ok && osArgs().PackageLevel(info.Uses[selector.Sel])
}

// osArgs names the os.Args variable.
func osArgs() Qualified { return Qualified{Package: "os", Name: "Args"} }
