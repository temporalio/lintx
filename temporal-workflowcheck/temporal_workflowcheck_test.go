package temporalworkflowcheck

import (
	"os"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

type temporalWorkflowcheckSuite struct {
	parallelsuite.Suite[*temporalWorkflowcheckSuite]
}

func TestWorkflowcheck(t *testing.T) {
	parallelsuite.Run(t, &temporalWorkflowcheckSuite{})
}

func (s *temporalWorkflowcheckSuite) TestAnalyzerExport() {
	analyzers := Analyzers
	s.Require().Len(analyzers, 1)
	a := analyzers[0]
	s.Require().NotNil(a)
	s.Equal("workflowcheck", a.Name)
	s.NoError(analysis.Validate(analyzers))

	for _, name := range []string{"decls", "skip"} {
		f := a.Flags.Lookup(name)
		s.Require().NotNil(f, "missing flag %q", name)
		s.Equal("", f.DefValue, "default for flag %q", name)
	}
}

func (s *temporalWorkflowcheckSuite) TestFlagValues() {
	a := newAnalyzer()
	s.NoError(a.Flags.Set("decls", `{"time.Now":false}`))
	s.NoError(a.Flags.Set("skip", `generated\.go$`))
}

func (s *temporalWorkflowcheckSuite) TestWorkflowOptions() {
	a := newAnalyzer()
	s.NoError(a.Flags.Set("decls", `{"time.Now":false,"flows.custom":true}`))
	s.NoError(a.Flags.Set("skip", `["skip{1,2}\\.go$","other\\.go$"]`))
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  analysistest.TestData(),
		Env:  append(os.Environ(), "GO111MODULE=off", "GOWORK=off", "GOPATH="+analysistest.TestData()),
	}, "flows")
	s.NoError(err)
	s.Len(pkgs, 1)
	s.Zero(packages.PrintErrors(pkgs))

	// golangci-lint accepts workflowcheck's map-backed facts, which analysistest rejects.
	graph, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, nil)
	s.NoError(err)
	result := graph.Roots[0]
	s.NoError(result.Err)
	diagnostics := result.Diagnostics
	s.Len(diagnostics, 1)
	message := diagnostics[0].Message
	s.Contains(message, "flows.helper -> ")
	s.Contains(message, "flows.custom")
	s.NotContains(message, "\n")
}

func (s *temporalWorkflowcheckSuite) TestEmptyPackage() {
	_, err := newAnalyzer().Run(&analysis.Pass{})
	s.NoError(err)
}
