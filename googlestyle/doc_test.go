package googlestyle_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/internal/ruletest"
)

type googlestyleSuite struct {
	parallelsuite.Suite[*googlestyleSuite]
}

func TestGooglestyle(t *testing.T) {
	parallelsuite.Run(t, &googlestyleSuite{})
}

func (s *googlestyleSuite) TestPackageDocListsAnalyzers() {
	t := s.T()
	ruletest.CheckPackageDoc(t, googlestyle.Analyzers)
}
