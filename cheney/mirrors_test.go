package cheney_test

import (
	"github.com/temporalio/lintx/cheney"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *cheneySuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, cheney.NewAnalyzers, cheney.RuleInfos())
}
