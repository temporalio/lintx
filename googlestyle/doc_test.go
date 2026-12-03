package googlestyle_test

import (
	"testing"

	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/internal/ruletest"
)

func TestPackageDocListsAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.CheckPackageDoc(t, googlestyle.Analyzers)
}
