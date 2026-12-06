package googlestyle_test

import (
	"testing"

	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestMirrors(t *testing.T) {
	t.Parallel()
	ruletest.CheckMirrors(t, googlestyle.NewAnalyzers, googlestyle.RuleInfos())
}
