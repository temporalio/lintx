package syntax

import (
	"go/ast"
)

// CalleeName returns the name a call is written with: the function's name or
// the selected method's name, or "" for any other expression.
func CalleeName(call *ast.CallExpr) string {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fun.Sel.Name
	}
	return ""
}
