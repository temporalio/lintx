package johnson_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/johnson"
)

// analyzerFor returns a new analyzer for ruleID, configured with root when
// it is not empty.
func analyzerFor(t *testing.T, ruleID, root string) *analysis.Analyzer {
	t.Helper()
	settings := ""
	if root != "" {
		settings = `{"root":"` + root + `"}`
	}
	return ruletest.Analyzer(t, johnson.NewAnalyzers, settings, ruleID)
}

type johnsonSuite struct {
	parallelsuite.Suite[*johnsonSuite]
}

func TestJohnson(t *testing.T) {
	parallelsuite.Run(t, &johnsonSuite{})
}

func (s *johnsonSuite) TestAnalyzers() {
	tests := []struct {
		ruleID   string
		root     string
		patterns []string
	}{
		{ruleID: "root-stdlib-only", root: "example.com/app", patterns: []string{"example.com/app/..."}},
		{ruleID: "no-dependency-types-in-domain", root: "example.com/domain", patterns: []string{"example.com/domain/..."}},
	}
	for _, test := range tests {
		s.Run(test.ruleID, func(s *johnsonSuite) {
			t := s.T()
			analysistest.Run(t, analysistest.TestData(), analyzerFor(t, test.ruleID, test.root), test.patterns...)
		})
	}
}

func (s *johnsonSuite) TestAnalyzersWithoutRoot() {
	for _, info := range rules() {
		s.Run(info.ID, func(s *johnsonSuite) {
			t := s.T()
			results := analysistest.Run(t, analysistest.TestData(), analyzerFor(t, info.ID, ""), "example.com/unrooted")
			for _, result := range results {
				if len(result.Diagnostics) != 0 {
					t.Errorf("%s reported %d diagnostics without a root, want 0", info.ID, len(result.Diagnostics))
				}
			}
		})
	}
}

func (s *johnsonSuite) TestBadFlag() {
	for _, info := range rules() {
		s.Run(info.ID, func(s *johnsonSuite) {
			t := s.T()
			analyzer := johnson.NewAnalyzers()[0]
			for _, candidate := range johnson.NewAnalyzers() {
				if candidate.Name == rule.AnalyzerName(info.ID) {
					analyzer = candidate
				}
			}
			if analyzer.Flags.Lookup("root") == nil {
				t.Fatalf("analyzer %s has no root flag", analyzer.Name)
			}
			if err := analyzer.Flags.Set("unknown", "1"); err == nil {
				t.Errorf("setting an unknown flag of %s: no error", analyzer.Name)
			}
		})
	}
}

// rules returns the package's rules.
func rules() []rule.Info {
	const source = "Ben Johnson, Standard Package Layout"
	return []rule.Info{
		{ID: "root-stdlib-only", Source: source, Summary: "the root domain package imports only the standard library"},
		{ID: "no-dependency-types-in-domain", Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"},
	}
}

func (s *johnsonSuite) TestAnalyzerDocs() {
	t := s.T()
	ruletest.CheckAnalyzers(t, rules(), johnson.Analyzers, "Ben Johnson")
}

// TestModuleRoot checks that, without the root flag, the package at the
// module path is the root domain package, and only it is checked.
func (s *johnsonSuite) TestModuleRoot() {
	for ruleID, module := range map[string]string{"root-stdlib-only": "stdlibmod", "no-dependency-types-in-domain": "typesmod"} {
		s.Run(ruleID, func(s *johnsonSuite) {
			t := s.T()
			analysistest.Run(t, filepath.Join(analysistest.TestData(), module), ruletest.Analyzer(t, johnson.NewAnalyzers, "", ruleID), "./...")
		})
	}
}
