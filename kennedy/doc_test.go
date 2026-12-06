package kennedy_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

type kennedySuite struct {
	parallelsuite.Suite[*kennedySuite]
}

func TestKennedy(t *testing.T) {
	parallelsuite.Run(t, &kennedySuite{})
}

func (s *kennedySuite) TestPackageDocListsAnalyzers() {
	t := s.T()
	ruletest.CheckPackageDoc(t, kennedy.Analyzers)
}
