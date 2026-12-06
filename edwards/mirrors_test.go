package edwards_test

import (
	"github.com/temporalio/lintx/edwards"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *edwardsSuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, edwards.NewAnalyzers, edwards.RuleInfos())
}
