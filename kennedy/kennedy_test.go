package kennedy_test

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

func (s *kennedySuite) TestAnalyzers() {
	t := s.T()
	ruletest.RunCases(t, kennedy.NewAnalyzers,
		ruletest.Case{Rule: "consistent-semantics", Patterns: []string{"semantics"}},
		ruletest.Case{Rule: "layer-direction", Patterns: []string{
			"api/...", "app/...", "business/core", "business/data", "foundation/base", "foundation/web", "unlayered",
		}},
		ruletest.Case{Rule: "no-same-layer-imports", Patterns: []string{"business/sdk/...", "business/domain/..."}},
		ruletest.Case{Rule: "foundation-no-logging", Patterns: []string{"foundation/logger", "foundation/noisy"}},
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
		ruletest.Case{Rule: "only-main-exits", Patterns: []string{"exits/...", "exitsdefault"}},
		ruletest.Case{Rule: "only-main-exits", Settings: `{"logging": ["customlog"]}`, Patterns: []string{"exitslog"}},
	)
}

func (s *kennedySuite) TestRejectedSettings() {
	tests := []struct {
		rule, settings, want string
	}{
		{"layer-direction", `{"layers": null}`, "flag layer_direction.layers: lists no layer"},
		{"layer-direction", `{"layers": [{"name": "x", "paths": ["a/["]}]}`, "flag layer_direction.layers: glob"},
		{"layer-direction", `{"layers": [{"paths": ["a/**"]}]}`, "flag layer_direction.layers: layer"},
		{"no-same-layer-imports", `{"shared": ["a/["]}`, "flag no_same_layer_imports.shared: glob"},
		{"foundation-no-logging", `{"foundation": "base"}`, "flag foundation_no_logging.foundation: names no layer"},
	}
	for _, test := range tests {
		s.Run(test.rule+" "+test.settings, func(s *kennedySuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, kennedy.NewAnalyzers, test.settings, test.rule)
			results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "unlayered")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.want) {
				t.Errorf("results %v, want an error containing %q", results, test.want)
			}
		})
	}
}

func (s *kennedySuite) TestBadFlags() {
	for _, ruleID := range []string{
		"layer-direction",
		"no-same-layer-imports",
		"foundation-no-logging",
	} {
		s.Run(ruleID, func(s *kennedySuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, kennedy.NewAnalyzers, `{"layers":[{"name":"foundation","paths":["src/**"],"unknown":1}]}`, ruleID)
			results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "unlayered")
			s.Require().NotEmpty(results)
			s.Require().ErrorContains(results[0].Err, "flag "+rule.AnalyzerName(ruleID)+".layers: not valid JSON")
			s.Require().ErrorContains(results[0].Err, `unknown field "unknown"`)
		})
	}
}

// ignoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type ignoreErrors struct{ *testing.T }

func (*ignoreErrors) Errorf(string, ...any) {}

func (s *kennedySuite) TestAnalyzerDocs() {
	t := s.T()
	const source = "Bill Kennedy, Ardan Labs (Ultimate Go, Service)"
	rules := []rule.Info{
		{ID: "consistent-semantics", Source: source, Summary: "each type uses value semantics or pointer semantics, never both"},
		{ID: "layer-direction", Source: source, Summary: "imports go down the layers api, app, business, foundation, never up"},
		{ID: "no-same-layer-imports", Source: source, Summary: "packages in the same layer do not import each other"},
		{ID: "foundation-no-logging", Source: source, Summary: "foundation packages do not log"},
		{ID: "only-main-exits", Source: source, Summary: "only func main shuts the program down"},
	}
	ruletest.CheckAnalyzers(t, rules, kennedy.Analyzers, source)
}
