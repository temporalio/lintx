package kennedy_test

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, kennedy.NewAnalyzers,
		ruletest.Case{Rule: "consistent-semantics", Patterns: []string{"semantics"}},
		ruletest.Case{Rule: "layer-direction", Patterns: []string{"app/...", "business/...", "foundation/...", "unlayered"}},
		ruletest.Case{
			Rule:     "no-same-layer-imports",
			Settings: `{"layers":[{"name":"svc","paths":["same/**"]}]}`,
			Patterns: []string{"same/..."},
		},
		ruletest.Case{
			Rule:     "foundation-no-logging",
			Settings: `{"layers":[{"name":"top","paths":["top/**"]},{"name":"base","paths":["base/**"]}],"foundation":"base"}`,
			Patterns: []string{"base/...", "top/..."},
		},
		ruletest.Case{Rule: "only-main-exits", Patterns: []string{"exits/..."}},
	)
}

func TestBadFlags(t *testing.T) {
	t.Parallel()
	for _, ruleID := range []string{
		"layer-direction",
		"no-same-layer-imports",
		"foundation-no-logging",
	} {
		t.Run(ruleID, func(t *testing.T) {
			t.Parallel()
			analyzer := ruletest.Analyzer(t, kennedy.NewAnalyzers, `{"layers":[{"name":"svc","unknown":1}]}`, ruleID)
			results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "unlayered")
			want := "flag " + rule.AnalyzerName(ruleID) + ".layers"
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), want) {
				t.Errorf("results %v, want an error naming %s", results, want)
			}
		})
	}
}

// ignoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type ignoreErrors struct{ *testing.T }

func (*ignoreErrors) Errorf(string, ...any) {}

func TestAnalyzerDocs(t *testing.T) {
	t.Parallel()
	const source = "Bill Kennedy, Ardan Labs (Ultimate Go, Service)"
	rules := []rule.Info{
		{ID: "consistent-semantics", Source: source, Summary: "each type uses value semantics or pointer semantics, never both"},
		{ID: "layer-direction", Source: source, Summary: "imports go down the layers app, business, foundation, never up"},
		{ID: "no-same-layer-imports", Source: source, Summary: "packages in the same layer do not import each other"},
		{ID: "foundation-no-logging", Source: source, Summary: "foundation packages do not log"},
		{ID: "only-main-exits", Source: source, Summary: "only func main shuts the program down"},
	}
	ruletest.CheckAnalyzers(t, rules, kennedy.Analyzers, source)
}
