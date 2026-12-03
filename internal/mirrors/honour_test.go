package mirrors_test

import (
	"go/ast"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
)

// callsOf returns an analyzer that reports each call of flagged, naming
// the checks in mixed as reporting the calls in a function called mixed.
func callsOf(mixed ...rule.Mirror) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "calls",
		Doc:  "reports calls of flagged",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				for _, decl := range file.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || fn.Body == nil {
						continue
					}
					category := ""
					if fn.Name.Name == "mixed" {
						category = mirrors.Category(mixed...)
					}
					ast.Inspect(fn.Body, func(node ast.Node) bool {
						if call, ok := node.(*ast.CallExpr); ok {
							if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "flagged" {
								pass.Report(analysis.Diagnostic{Pos: call.Pos(), Message: "call of flagged", Category: category})
							}
						}
						return true
					})
				}
			}
			return nil, nil
		},
	}
}

func TestHonour(t *testing.T) {
	t.Parallel()
	revive := rule.Check(rule.Revive, "defer")
	gocritic := rule.Check("gocritic", "deferInLoop")
	info := rule.Info{ID: "calls"}.Mirroring(revive, gocritic)
	analysistest.Run(t, analysistest.TestData(), mirrors.Honour(callsOf(revive, gocritic), info), "honour")
}

func TestHonourWithoutMirrors(t *testing.T) {
	t.Parallel()
	analyzer := callsOf()
	run := analyzer.Run
	if got := mirrors.Honour(analyzer, rule.Info{ID: "calls"}); got != analyzer || got.Run == nil || run == nil {
		t.Errorf("Honour() of a rule that mirrors nothing changed the analyzer")
	}
	if rule.Whole("x") != (rule.Mirror{Linter: "x"}) {
		t.Errorf("Whole() names a check")
	}
}
