package repoconventions_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/repoconventions"
)

func TestPackageDocListsAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.CheckPackageDoc(t, repoconventions.Analyzers)
}
