package hygiene_test

import (
	"testing"

	"github.com/temporalio/lintx/hygiene"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, hygiene.NewAnalyzers, hygiene.RuleInfos())
}
