package testconventions_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/testconventions"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	rules := testconventions.Rules()
	ruletest.CheckAnalyzers(t, rules, testconventions.Analyzers, "Temporal convention")
	var got []string
	for _, info := range rules {
		got = append(got, info.ID)
	}
	want := []string{
		"testify-assertions-only", "require-in-setup", "advance-mock-clock", "clock-injected", "test-logger",
		"error-log-opt-out-comment", "failpoints-over-interfaces", "failpoint-key-enum", "failpoint-handle-released",
		"failpoint-wait-context", "test-helper-build-tag", "test-imports-build-tag", "rejection-tested",
		"duplicated-test-helpers", "test-max-wait", "doc-go",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("rules mismatch (-want +got):\n%s", diff)
	}
}

// failing is an analysistest.Testing that ignores the errors analysistest
// reports, so a test can check the error of an analyzer that fails.
type failing struct{ *testing.T }

func (*failing) Errorf(string, ...any) {}

func TestBadSettingsAreRejected(t *testing.T) {
	t.Parallel()
	tests := []struct {
		id   string
		raw  string
		flag string
	}{
		{id: "require-in-setup", raw: `{"setup": "("}`, flag: "require_in_setup.setup"},
		{id: "failpoints-over-interfaces", raw: `{"pattern": "("}`, flag: "failpoints_over_interfaces.pattern"},
		{id: "test-helper-build-tag", raw: `{"pattern": "("}`, flag: "test_helper_build_tag.pattern"},
		{id: "rejection-tested", raw: `{"entries": [{"name": "x", "functions": "("}]}`, flag: "rejection_tested.entries"},
		{id: "rejection-tested", raw: `{"entries": [{"name": "x", "packages": "("}]}`, flag: "rejection_tested.entries"},
		{id: "rejection-tested", raw: `{"entries": [{"name": "x", "mention": "("}]}`, flag: "rejection_tested.entries"},
		{id: "rejection-tested", raw: `{"entries": [{"bogus": 1}]}`, flag: "rejection_tested.entries"},
		{id: "test-max-wait", raw: `{"max": "soon"}`, flag: "test_max_wait.max"},
		{id: "duplicated-test-helpers", raw: `{"minStatements": "two"}`, flag: "duplicated_test_helpers.minStatements"},
	}
	for _, test := range tests {
		t.Run(test.id+" "+test.raw, func(t *testing.T) {
			t.Parallel()
			analyzer := ruletest.Analyzer(t, testconventions.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&failing{T: t}, analysistest.TestData(), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
