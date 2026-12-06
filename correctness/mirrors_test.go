package correctness_test

import (
	"github.com/temporalio/lintx/correctness"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *correctnessSuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, correctness.NewAnalyzers, correctness.RuleInfos())
}
