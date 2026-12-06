package lintx_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/analyzerregistry"
	"go.temporal.io/testx/parallelsuite"
)

type analyzerExportsSuite struct {
	parallelsuite.Suite[*analyzerExportsSuite]
}

func TestAnalyzerExports(t *testing.T) {
	parallelsuite.Run(t, &analyzerExportsSuite{})
}

func (s *analyzerExportsSuite) TestUniqueNames() {
	packagesByName := make(map[string]string)
	for pkg, analyzers := range analyzerregistry.ByPackage {
		for _, a := range analyzers {
			previous, exists := packagesByName[a.Name]
			s.Require().False(exists, "analyzer %q exported by both %s and %s", a.Name, previous, pkg)
			packagesByName[a.Name] = pkg
		}
	}
}
