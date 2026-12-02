package ruletest_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/internal/setting"
)

// funcsRule is the rule ID of the analyzer build makes.
const funcsRule = "test-funcs"

// funcsSettings are the settings of funcsRule's analyzer.
type funcsSettings struct {
	Limit   int               `json:"limit"`
	Names   []string          `json:"names"`
	Pattern string            `json:"pattern"`
	Pairs   map[string]string `json:"pairs"`
}

// build builds one analyzer for funcsRule, with flags.
func build() []*analysis.Analyzer {
	analyzer := reporting(funcsRule, "func %s")
	setting.Plain(analyzer, funcsSettings{Limit: 1}, nil)
	return []*analysis.Analyzer{analyzer}
}

func TestRunCases(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, build,
		ruletest.Case{Rule: funcsRule, Patterns: []string{"sample"}},
		ruletest.Case{Rule: funcsRule, Settings: `{}`, Patterns: []string{"sample"}},
	)
}

func TestRunCasesOnce(t *testing.T) {
	t.Parallel()
	ruletest.RunCasesOnce(t, build,
		ruletest.Case{Rule: funcsRule, Patterns: []string{"sample"}},
		ruletest.Case{Rule: funcsRule, Settings: `{"limit": 3}`, Patterns: []string{"sample"}},
	)
}

func TestFlags(t *testing.T) {
	t.Parallel()
	analyzer := build()[0]
	got, err := ruletest.Flags(analyzer, `{"limit": 3, "names": ["a", "b"], "pattern": "x,y", "pairs": {"a": "b"}}`)
	if err != nil {
		t.Fatalf("Flags() error = %v", err)
	}
	want := map[string]string{"limit": "3", "names": "a,b", "pattern": "x,y", "pairs": `{"a": "b"}`}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Flags() mismatch (-want +got):\n%s", diff)
	}
	if _, err := ruletest.Flags(analyzer, `{"unknown": 1}`); err == nil {
		t.Errorf("Flags() of an unknown flag: no error")
	}
	if _, err := ruletest.Flags(analyzer, `[]`); err == nil {
		t.Errorf("Flags() of a list: no error")
	}
}

func TestAnalyzerFailures(t *testing.T) {
	t.Parallel()
	missing := record(func(r ruletest.Reporter) { ruletest.Analyzer(r, build, "", "test-absent") })
	if !missing.fatal || len(contains(missing.errors, "no analyzer for test-absent")) > 0 {
		t.Errorf("finding an absent rule: fatal %v, errors %q", missing.fatal, missing.errors)
	}
	broken := record(func(r ruletest.Reporter) { ruletest.Analyzer(r, build, `{"unknown": 1}`, funcsRule) })
	if !broken.fatal || len(contains(broken.errors, `has no flag "unknown"`)) > 0 {
		t.Errorf("building with bad settings: fatal %v, errors %q", broken.fatal, broken.errors)
	}
}

// rules returns two rules with analyzers that match them.
func rules() ([]rule.Info, []*analysis.Analyzer) {
	infos := []rule.Info{
		{ID: "test-a", Source: "Test Author, a book", Summary: "first"},
		{ID: "test-b", Source: "Test Author, a talk", Summary: "second"},
	}
	run := func(*analysis.Pass) (any, error) { return nil, nil }
	analyzers := []*analysis.Analyzer{
		{Name: "test_a", Doc: "first\n\nmore\n\nSource: Test Author, a book.", Run: run},
		{Name: "test_b", Doc: "second\n\nmore\n\nSource: Test Author, a talk.", Run: run},
	}
	return infos, analyzers
}

func TestCheckAnalyzers(t *testing.T) {
	t.Parallel()
	infos, analyzers := rules()
	ruletest.CheckAnalyzers(t, infos, analyzers, "Test Author")
	wrong := record(func(r ruletest.Reporter) { ruletest.CheckAnalyzers(r, infos, analyzers, "Other Author") })
	if missing := contains(wrong.errors, `rule test-a source "Test Author, a book" does not start with "Other Author"`); len(missing) > 0 {
		t.Errorf("errors %q lack %q", wrong.errors, missing)
	}
	analyzers[1] = &analysis.Analyzer{Name: "test_c", Doc: "unrelated", Run: analyzers[0].Run}
	mismatched := record(func(r ruletest.Reporter) { ruletest.CheckAnalyzers(r, infos, analyzers, "Test Author") })
	if missing := contains(mismatched.errors,
		`analyzer 1 name = "test_c", want "test_b"`,
		`analyzer test_c doc "unrelated" does not start with the summary`,
		`analyzer test_c doc "unrelated" does not end citing "Test Author, a talk"`,
	); len(missing) > 0 {
		t.Errorf("errors %q lack %q", mismatched.errors, missing)
	}
	short := record(func(r ruletest.Reporter) { ruletest.CheckAnalyzers(r, infos, analyzers[:1], "Test Author") })
	if !short.fatal {
		t.Errorf("more rules than analyzers: errors %q, want a fatal failure", short.errors)
	}
	invalid := record(func(r ruletest.Reporter) {
		ruletest.CheckAnalyzers(r, infos[:1], []*analysis.Analyzer{{Name: "test-a", Doc: "first\n\nSource: Test Author, a book."}}, "Test Author")
	})
	if len(invalid.errors) == 0 {
		t.Errorf("an invalid analyzer: no errors")
	}
}
