package opaqueerrors_test

import (
	"testing"

	"github.com/temporalio/lintx/opaqueerrors"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCancellationReplacement(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), opaqueerrors.Analyzer, "adapter")
}
