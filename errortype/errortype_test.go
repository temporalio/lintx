package errortype_test

import (
	"testing"

	"github.com/temporalio/lintx/errortype"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestStyleCheck(t *testing.T) {
	a := errortype.Analyzers[0]
	analysistest.Run(t, analysistest.TestData(), a, "defaultstyle")

	if err := a.Flags.Set("style-check", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "enabledstyle")
}
