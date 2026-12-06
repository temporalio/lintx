package codereview_test

import (
	"github.com/temporalio/lintx/codereview"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *codereviewSuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, codereview.NewAnalyzers, codereview.RuleInfos())
}
