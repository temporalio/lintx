package specificerror_test

import (
	"testing"

	"github.com/temporalio/lintx/specificerror"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRejections(t *testing.T) {
	t.Parallel()

	analysistest.Run(t, analysistest.TestData(), specificerror.Analyzer, "rejections")
}
