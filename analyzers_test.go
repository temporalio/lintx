package lintx_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/analyzerregistry"
	"github.com/temporalio/lintx/workflowcheck"
	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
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

func (s *analyzerExportsSuite) TestWorkflowcheck() {
	analyzers := workflowcheck.Analyzers
	s.Len(analyzers, 1)
	a := analyzers[0]
	s.NotNil(a)
	s.Equal("workflowcheck", a.Name)
	s.NoError(analysis.Validate(analyzers))

	for _, name := range []string{"decls", "skip"} {
		f := a.Flags.Lookup(name)
		s.NotNil(f, "missing flag %q", name)
		s.Equal("", f.DefValue, "default for flag %q", name)
	}
}
