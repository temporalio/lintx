package ruletest

import (
	"context"
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/packages"
)

// LoadWithoutDependencySyntax loads packages the way the driver does:
// syntax for the packages being checked, and export data for their
// dependencies, which keep no syntax and an empty types.Info. Rules that
// read their dependencies' source are tested with it.
func LoadWithoutDependencySyntax(ctx context.Context, t Reporter, dir string, patterns ...string) []*packages.Package {
	t.Helper()
	config := &packages.Config{Mode: packages.LoadSyntax | packages.NeedModule, Dir: dir, Context: ctx}
	pkgs, err := packages.Load(config, patterns...)
	if err != nil {
		t.Fatalf("loading %v: %v", patterns, err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if slices.Contains(pkgs, pkg) {
			return
		}
		pkg.Syntax = nil
		pkg.TypesInfo = &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
	})
	return pkgs
}
