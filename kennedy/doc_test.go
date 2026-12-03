package kennedy_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/kennedy"
)

func TestPackageDocListsAnalyzers(t *testing.T) {
	t.Parallel()
	ruletest.CheckPackageDoc(t, kennedy.Analyzers)
}
