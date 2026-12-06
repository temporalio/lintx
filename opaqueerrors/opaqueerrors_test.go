package opaqueerrors_test

import (
	"testing"

	"github.com/temporalio/lintx/opaqueerrors"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"
)

type opaqueerrorsSuite struct {
	parallelsuite.Suite[*opaqueerrorsSuite]
}

func TestOpaqueErrors(t *testing.T) {
	parallelsuite.Run(t, &opaqueerrorsSuite{})
}

func (s *opaqueerrorsSuite) TestCancellationReplacement() {
	analysistest.Run(s.T(), analysistest.TestData(), opaqueerrors.Analyzer, "adapter")
}
