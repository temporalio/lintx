package googlestyle_test

import (
	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/internal/ruletest"
)

func (s *googlestyleSuite) TestMirrors() {
	t := s.T()
	ruletest.CheckMirrors(t, googlestyle.NewAnalyzers, googlestyle.RuleInfos())
}
