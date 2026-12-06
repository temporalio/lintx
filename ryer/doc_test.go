package ryer_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/ryer"
)

type ryerSuite struct {
	parallelsuite.Suite[*ryerSuite]
}

func TestRyer(t *testing.T) {
	parallelsuite.Run(t, &ryerSuite{})
}

func (s *ryerSuite) TestPackageDocListsAnalyzers() {
	t := s.T()
	ruletest.CheckPackageDoc(t, ryer.Analyzers)
}
