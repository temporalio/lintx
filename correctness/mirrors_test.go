package correctness_test

import (
	"testing"

	"github.com/temporalio/lintx/correctness"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, correctness.NewAnalyzers, correctness.RuleInfos())
}
