package kennedy_test

import (
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

func (s *kennedySuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, kennedy.NewAnalyzers, kennedy.RuleInfos())
}
