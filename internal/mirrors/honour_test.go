package mirrors_test

import (
	"go/ast"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
)

// calls returns an analyzer that reports each call of flagged.
func calls() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "calls",
		Doc:  "reports calls of flagged",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				ast.Inspect(file, func(node ast.Node) bool {
					if call, ok := node.(*ast.CallExpr); ok {
						if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "flagged" {
							pass.Reportf(call.Pos(), "call of flagged")
						}
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

func TestHonour(t *testing.T) {
	t.Parallel()
	info := rule.Info{ID: "calls"}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop"))
	analysistest.Run(t, analysistest.TestData(), mirrors.Honour(calls(), info), "honour")
}

func TestHonourWithoutMirrors(t *testing.T) {
	t.Parallel()
	analysistest.Run(t, analysistest.TestData(), mirrors.Honour(calls(), rule.Info{ID: "calls"}), "unmirrored")
}

func TestHonourAll(t *testing.T) {
	t.Parallel()
	rules := []rule.Info{
		rule.Info{ID: "calls"}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop")),
		{ID: "other"},
	}
	analysistest.Run(t, analysistest.TestData(), mirrors.HonourAll([]*analysis.Analyzer{calls()}, rules)[0], "honour")
	defer func() {
		if recover() == nil {
			t.Errorf("HonourAll() with a mirroring rule that has no analyzer did not panic")
		}
	}()
	mirrors.HonourAll(nil, rules)
}
