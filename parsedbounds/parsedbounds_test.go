package parsedbounds_test

import (
	"testing"

	"github.com/temporalio/lintx/parsedbounds"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestParsedSlices(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), parsedbounds.Analyzer, "parsed")
}
