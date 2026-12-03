package ryer_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/ryer"
)

func TestPackageDocListsAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.CheckPackageDoc(t, ryer.Analyzers)
}
