package edwards_test

import (
	"testing"

	"github.com/temporalio/lintx/edwards"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, edwards.NewAnalyzers, edwards.RuleInfos())
}
