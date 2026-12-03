package codereview_test

import (
	"testing"

	"github.com/temporalio/lintx/codereview"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, codereview.NewAnalyzers, codereview.RuleInfos())
}
