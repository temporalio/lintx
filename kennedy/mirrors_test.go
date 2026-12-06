package kennedy_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, kennedy.NewAnalyzers, kennedy.RuleInfos())
}
