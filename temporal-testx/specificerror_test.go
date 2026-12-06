package temporaltestx_test

import (
	"testing"

	"github.com/temporalio/lintx/temporal-testx"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"
)

type specificerrorSuite struct {
	parallelsuite.Suite[*specificerrorSuite]
}

func TestSpecificError(t *testing.T) {
	parallelsuite.Run(t, &specificerrorSuite{})
}

func (s *specificerrorSuite) TestRejections() {
	analysistest.Run(s.T(), analysistest.TestData(), temporaltestx.Analyzers[0], "temporal-testx/rejections")
}
