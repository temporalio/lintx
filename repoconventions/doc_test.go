package repoconventions_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/repoconventions"
)

type repoconventionsSuite struct {
	parallelsuite.Suite[*repoconventionsSuite]
}

func TestRepoconventions(t *testing.T) {
	parallelsuite.Run(t, &repoconventionsSuite{})
}

func (s *repoconventionsSuite) TestPackageDocListsAnalyzers() {
	t := s.T()
	ruletest.CheckPackageDoc(t, repoconventions.Analyzers)
}
