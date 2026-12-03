package ruletest_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestCheckMirrorsTable(t *testing.T) {
	t.Parallel()
	build := func() []*analysis.Analyzer { return nil }
	rules := []rule.Info{
		{ID: "a"},
		{ID: "a"},
		rule.Info{ID: "b"}.Mirroring(rule.Mirror{Check: "x"}),
		rule.Info{ID: "c"}.Mirroring(rule.Whole(rule.Revive)),
	}
	got := record(func(r ruletest.Reporter) { ruletest.CheckMirrorsTable(r, rules) })
	if missing := contains(got.errors, "rule a is listed twice", "rule b has an incomplete mirror", "rule c has an incomplete mirror"); len(missing) > 0 {
		t.Errorf("errors %q lack %q", got.errors, missing)
	}
	ruletest.CheckMirrors(t, build, []rule.Info{{ID: "a"}})
}
