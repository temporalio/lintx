package parsedbounds_test

import (
	"testing"

	"github.com/temporalio/lintx/parsedbounds"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"
)

type parsedboundsSuite struct {
	parallelsuite.Suite[*parsedboundsSuite]
}

func TestParsedBounds(t *testing.T) {
	parallelsuite.Run(t, &parsedboundsSuite{})
}

func (s *parsedboundsSuite) TestParsedSlices() {
	analysistest.Run(s.T(), analysistest.TestData(), parsedbounds.Analyzer, "parsed")
}
