package valsorda_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/valsorda"
)

func TestRules(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, valsorda.NewAnalyzers,
		ruletest.Case{Rule: "constant-time-compare", Patterns: []string{"compare"}},
		ruletest.Case{Rule: "no-homemade-crypto", Patterns: []string{"homemade"}},
		ruletest.Case{Rule: "no-hand-seeded-rng", Patterns: []string{"seeded"}},
	)
}

func TestHomemadeCryptoFlag(t *testing.T) {
	t.Parallel()
	analyzer := ruletest.Analyzer(t, valsorda.NewAnalyzers, "", "no-homemade-crypto")
	if got := analyzer.Flags.Lookup("allowed").DefValue; got != "filippo.io/**" {
		t.Errorf("allowed flag default = %q, want filippo.io/**", got)
	}
}

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	const source = "Filippo Valsorda"
	rules := []rule.Info{
		{ID: "constant-time-compare", Source: source, Summary: "compare secrets in constant time"},
		{ID: "no-homemade-crypto", Source: source, Summary: "no home-made or unapproved cryptography"},
		{ID: "no-hand-seeded-rng", Source: source, Summary: "do not seed random generators by hand for security purposes"},
	}
	ruletest.CheckAnalyzers(t, rules, valsorda.Analyzers, source)
}
