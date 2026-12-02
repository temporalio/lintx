package johnson_test

import (
	"path/filepath"
	"testing"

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

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		ruleID   string
		root     string
		patterns []string
	}{
		{ruleID: "root-stdlib-only", root: "example.com/app", patterns: []string{"example.com/app/..."}},
		{ruleID: "no-sibling-dependency-imports", root: "example.com/sib", patterns: []string{"example.com/sib/..."}},
		{ruleID: "single-wiring-package", root: "example.com/wire", patterns: []string{"example.com/wire/..."}},
		{ruleID: "shared-mock-package", root: "example.com/mocks", patterns: []string{"example.com/mocks/..."}},
		{ruleID: "no-dependency-types-in-domain", root: "example.com/domain", patterns: []string{"example.com/domain/..."}},
	}
	for _, test := range tests {
		t.Run(test.ruleID, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, analysistest.TestData(), analyzerFor(t, test.ruleID, test.root), test.patterns...)
		})
	}
}

func TestAnalyzersWithoutRoot(t *testing.T) {
	t.Parallel()
	for _, info := range rules() {
		t.Run(info.ID, func(t *testing.T) {
			t.Parallel()
			results := analysistest.Run(t, analysistest.TestData(), analyzerFor(t, info.ID, ""), "example.com/unrooted")
			for _, result := range results {
				if len(result.Diagnostics) != 0 {
					t.Errorf("%s reported %d diagnostics without a root, want 0", info.ID, len(result.Diagnostics))
				}
			}
		})
	}
}

func TestBadFlag(t *testing.T) {
	t.Parallel()
	for _, info := range rules() {
		t.Run(info.ID, func(t *testing.T) {
			t.Parallel()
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
		{ID: "no-sibling-dependency-imports", Source: source, Summary: "dependency subpackages import the root domain package and never each other"},
		{ID: "single-wiring-package", Source: source, Summary: "only package main imports more than one dependency subpackage"},
		{ID: "shared-mock-package", Source: source, Summary: "mocks live in one shared package named mock"},
		{ID: "no-dependency-types-in-domain", Source: source, Summary: "the root domain package's declarations expose no types from outside the standard library"},
	}
}

func TestAnalyzerDocs(t *testing.T) {
	t.Parallel()
	ruletest.CheckAnalyzers(t, rules(), johnson.Analyzers, "Ben Johnson")
}

// TestOnlyMainModuleHasARoot checks that packages of other modules are never
// treated as dependency subpackages, so a main-module package importing
// several of them is not reported, and that the rules do not apply to
// packages of other modules being checked.
// TestModuleWithoutRootPackage checks that a module with no package at its
// root, which does not use the layout, gets no layering findings.
func TestModuleWithoutRootPackage(t *testing.T) {
	t.Parallel()
	for _, ruleID := range []string{"no-sibling-dependency-imports", "single-wiring-package", "shared-mock-package"} {
		t.Run(ruleID, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(analysistest.TestData(), "noroot")
			analysistest.Run(t, dir, analyzerFor(t, ruleID, ""), "example.com/noroot/...")
		})
	}
}

func TestOnlyMainModuleHasARoot(t *testing.T) {
	t.Parallel()
	for _, ruleID := range []string{"no-sibling-dependency-imports", "single-wiring-package"} {
		t.Run(ruleID, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(analysistest.TestData(), "modmode")
			analysistest.Run(t, dir, analyzerFor(t, ruleID, ""), "example.com/mainmod/...", "example.com/dep/...")
		})
	}
}
