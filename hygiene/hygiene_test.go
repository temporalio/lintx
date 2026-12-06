package hygiene_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/hygiene"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

type hygieneSuite struct {
	parallelsuite.Suite[*hygieneSuite]
}

func TestHygiene(t *testing.T) {
	parallelsuite.Run(t, &hygieneSuite{})
}

func (s *hygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, hygiene.NewAnalyzers,
		ruletest.Case{Rule: "no-goto", Patterns: []string{"gotos"}},
		ruletest.Case{Rule: "marker-comments", Patterns: []string{"markers"}},
		ruletest.Case{Rule: "repeated-strings", Patterns: []string{"literals"}},
		ruletest.Case{Rule: "repeated-strings", Settings: `{"minimum": 2}`, Patterns: []string{"repeatedtwo"}},
		ruletest.Case{Rule: "repeated-strings", Settings: `{"minimumLength": 1}`, Patterns: []string{"repeatedshort"}},
		ruletest.Case{Rule: "select-done", Patterns: []string{"selects"}},
		ruletest.Case{Rule: "goroutine-send", Patterns: []string{"sends"}},
		ruletest.Case{Rule: "lock-blocking", Patterns: []string{"locks"}},
		ruletest.Case{Rule: "lock-order", Patterns: []string{"lockorder"}},
		ruletest.Case{Rule: "black-box-tests", Patterns: []string{"whitebox", "testonly"}},
		ruletest.Case{Rule: "test-ports", Patterns: []string{"ports"}},
		ruletest.Case{Rule: "test-paths", Patterns: []string{"paths", "paths_old"}},
		ruletest.Case{Rule: "benchmark-loop", Patterns: []string{"benchmarks", "benchmarks_old"}},
	)
}

// ignoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type ignoreErrors struct{ *testing.T }

func (*ignoreErrors) Errorf(string, ...any) {}

func (s *hygieneSuite) TestBadFlags() {
	for _, flag := range []string{"minimum", "minimumLength"} {
		s.Run(flag, func(s *hygieneSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, hygiene.NewAnalyzers, `{"`+flag+`": "three"}`, "repeated-strings")
			results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "repeatedtwo")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag repeated_strings."+flag+": ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}

func (s *hygieneSuite) TestAnalyzers() {
	t := s.T()
	const source = "general Go hygiene"
	rules := []rule.Info{
		{ID: "no-goto", Source: source, Summary: "no goto"},
		{ID: "marker-comments", Source: source, Summary: "no XXX, HACK or BUG markers in comments"},
		{ID: "repeated-strings", Source: source, Summary: "no string literal repeated three or more times in a package"},
		{ID: "select-done", Source: source, Summary: "every blocking select also waits on ctx.Done()"},
		{ID: "goroutine-send", Source: source, Summary: "goroutines send on buffered channels or select on ctx.Done()"},
		{ID: "lock-blocking", Source: source, Summary: "no lock held across a blocking call"},
		{ID: "lock-order", Source: source, Summary: "functions taking several locks document the lock order"},
		{ID: "black-box-tests", Source: source, Summary: "black-box tests use an external _test package"},
		{ID: "test-ports", Source: source, Summary: "no hardcoded ports in tests"},
		{ID: "test-paths", Source: source, Summary: "no hardcoded or hand-made temporary paths in tests"},
		{ID: "benchmark-loop", Source: source, Summary: "benchmarks use b.Loop() or reset the timer correctly"},
	}
	ruletest.CheckAnalyzers(t, rules, hygiene.Analyzers, source)
}
