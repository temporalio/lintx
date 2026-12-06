// Package analyzerregistry shares analyzer registrations between test suites.
package analyzerregistry

import (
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
	temporalworkflowcheck "github.com/temporalio/lintx/temporal-workflowcheck"
	"github.com/temporalio/lintx/testconventions"
	"github.com/temporalio/lintx/valsorda"
	"go.uber.org/nilaway"
	"golang.org/x/tools/go/analysis"
)

const ModulePath = "github.com/temporalio/lintx"

// ByPackage lists the analyzer exports checked by the analyzer export and preset tests.
var ByPackage = map[string][]*analysis.Analyzer{
	"fillmore-labs.com/errortype/analyzer": {errortype.Analyzer},
	ModulePath + "/bourgon":                bourgon.Analyzers,
	ModulePath + "/cheney":                 cheney.Analyzers,
	ModulePath + "/codereview":             codereview.Analyzers,
	ModulePath + "/conventions":            conventions.Analyzers,
	ModulePath + "/correctness":            correctness.Analyzers,
	ModulePath + "/edwards":                edwards.Analyzers,
	ModulePath + "/googlestyle":            googlestyle.Analyzers,
	ModulePath + "/hygiene":                hygiene.Analyzers,
	ModulePath + "/johnson":                johnson.Analyzers,
	ModulePath + "/kennedy":                kennedy.Analyzers,
	ModulePath + "/opaqueerrors":           {opaqueerrors.Analyzer},
	ModulePath + "/parsedbounds":           {parsedbounds.Analyzer},
	ModulePath + "/repoconventions":        repoconventions.Analyzers,
	ModulePath + "/ryer":                   ryer.Analyzers,
	ModulePath + "/structure":              structure.Analyzers,
	ModulePath + "/temporal-testx":         temporaltestx.Analyzers,
	ModulePath + "/testconventions":        testconventions.Analyzers,
	ModulePath + "/valsorda":               valsorda.Analyzers,
	ModulePath + "/temporal-workflowcheck": temporalworkflowcheck.Analyzers,
	"go.uber.org/nilaway":                  {nilaway.Analyzer},
}
