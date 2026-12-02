package syntax

import (
	"go/ast"
	"go/types"
)

// FunctionBodies maps each function and method the files declare with a
// body to that body.
func FunctionBodies(info *types.Info, files []*ast.File) map[types.Object]*ast.BlockStmt {
	bodies := map[types.Object]*ast.BlockStmt{}
	for _, decl := range FuncDecls(files) {
		bodies[info.Defs[decl.Name]] = decl.Body
	}
	return bodies
}

// GoroutineBody returns the body of the function a go statement runs: a
// function literal's body, or the body bodies records for a function or
// method called by name. It returns nil for anything else.
func GoroutineBody(info *types.Info, bodies map[types.Object]*ast.BlockStmt, statement *ast.GoStmt) *ast.BlockStmt {
	fun := ast.Unparen(statement.Call.Fun)
	switch generic := fun.(type) {
	case *ast.IndexExpr:
		fun = generic.X
	case *ast.IndexListExpr:
		fun = generic.X
	}
	switch fun := fun.(type) {
	case *ast.FuncLit:
		return fun.Body
	case *ast.Ident:
		return bodies[info.Uses[fun]]
	case *ast.SelectorExpr:
		return bodies[info.Uses[fun.Sel]]
	}
	return nil
}
