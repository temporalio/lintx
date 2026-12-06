package lintx_test

import (
	"testing"

	errortype "fillmore-labs.com/errortype/analyzer"
	"github.com/temporalio/lintx/bourgon"
	"github.com/temporalio/lintx/cheney"
	"github.com/temporalio/lintx/codereview"
	"github.com/temporalio/lintx/conventions"
	"github.com/temporalio/lintx/correctness"
	"github.com/temporalio/lintx/edwards"
	"github.com/temporalio/lintx/googlestyle"
	"github.com/temporalio/lintx/hygiene"
	"github.com/temporalio/lintx/johnson"
	"github.com/temporalio/lintx/kennedy"
	"github.com/temporalio/lintx/opaqueerrors"
	"github.com/temporalio/lintx/parsedbounds"
	"github.com/temporalio/lintx/repoconventions"
	"github.com/temporalio/lintx/ryer"
	"github.com/temporalio/lintx/structure"
	temporaltestx "github.com/temporalio/lintx/temporal-testx"
	"github.com/temporalio/lintx/testconventions"
	"github.com/temporalio/lintx/valsorda"
	"github.com/temporalio/lintx/workflowcheck"
	"go.temporal.io/testx/parallelsuite"
	"go.uber.org/nilaway"
	"golang.org/x/tools/go/analysis"
)

const lintxModule = "github.com/temporalio/lintx"

var analyzersByPackage = map[string][]*analysis.Analyzer{
	"fillmore-labs.com/errortype/analyzer": {errortype.Analyzer},
	lintxModule + "/bourgon":               bourgon.Analyzers,
	lintxModule + "/cheney":                cheney.Analyzers,
	lintxModule + "/codereview":            codereview.Analyzers,
	lintxModule + "/conventions":           conventions.Analyzers,
	lintxModule + "/correctness":           correctness.Analyzers,
	lintxModule + "/edwards":               edwards.Analyzers,
	lintxModule + "/googlestyle":           googlestyle.Analyzers,
	lintxModule + "/hygiene":               hygiene.Analyzers,
	lintxModule + "/johnson":               johnson.Analyzers,
	lintxModule + "/kennedy":               kennedy.Analyzers,
	lintxModule + "/opaqueerrors":          {opaqueerrors.Analyzer},
	lintxModule + "/parsedbounds":          {parsedbounds.Analyzer},
	lintxModule + "/repoconventions":       repoconventions.Analyzers,
	lintxModule + "/ryer":                  ryer.Analyzers,
	lintxModule + "/structure":             structure.Analyzers,
	lintxModule + "/temporal-testx":        temporaltestx.Analyzers,
	lintxModule + "/testconventions":       testconventions.Analyzers,
	lintxModule + "/valsorda":              valsorda.Analyzers,
	lintxModule + "/workflowcheck":         workflowcheck.Analyzers,
	"go.uber.org/nilaway":                  {nilaway.Analyzer},
}

type analyzerExportsSuite struct {
	parallelsuite.Suite[*analyzerExportsSuite]
}

func TestAnalyzerExports(t *testing.T) {
	parallelsuite.Run(t, &analyzerExportsSuite{})
}

func (s *analyzerExportsSuite) TestUniqueNames() {
	packagesByName := make(map[string]string)
	for pkg, analyzers := range analyzersByPackage {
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
