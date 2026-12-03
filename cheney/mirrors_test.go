package cheney_test

import (
	"testing"

	"github.com/temporalio/lintx/cheney"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, cheney.NewAnalyzers, cheney.RuleInfos())
}
