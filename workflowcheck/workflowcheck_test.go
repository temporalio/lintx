package workflowcheck_test

import (
	"os"
	"strings"
	"testing"

	"github.com/temporalio/lintx/workflowcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

func TestWorkflowOptions(t *testing.T) {
	a := workflowcheck.Analyzers[0]
	if err := a.Flags.Set("decls", `{"time.Now":false,"flows.custom":true}`); err != nil {
		t.Fatal(err)
	}
	if err := a.Flags.Set("skip", `["skip{1,2}\\.go$","other\\.go$"]`); err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  analysistest.TestData(),
		Env:  append(os.Environ(), "GO111MODULE=off", "GOWORK=off", "GOPATH="+analysistest.TestData()),
	}, "flows")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 || packages.PrintErrors(pkgs) != 0 {
		t.Fatalf("could not load flows: %v", pkgs)
	}

	// golangci-lint accepts workflowcheck's map-backed facts, which analysistest rejects.
	graph, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	result := graph.Roots[0]
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	diagnostics := result.Diagnostics
	if len(diagnostics) != 1 ||
		!strings.Contains(diagnostics[0].Message, "flows.helper -> ") ||
		!strings.Contains(diagnostics[0].Message, "flows.custom") ||
		strings.Contains(diagnostics[0].Message, "\n") {
		t.Fatalf("want one single-line diagnostic tracing flows.helper to flows.custom, got %v", diagnostics)
	}
}

func TestEmptyPackage(t *testing.T) {
	_, err := workflowcheck.Analyzers[0].Run(&analysis.Pass{})
	if err != nil {
		t.Fatal(err)
	}
}
