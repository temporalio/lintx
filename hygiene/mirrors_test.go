package hygiene_test

import (
	"github.com/temporalio/lintx/hygiene"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *hygieneSuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, hygiene.NewAnalyzers, hygiene.RuleInfos())
}
