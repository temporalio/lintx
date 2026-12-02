package johnson_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/temporalio/lintx/internal/ruletest"
)

// TestDependencySubpackagesFromExportData checks that imported packages of
// the module are classified from their source even when they are not among
// the packages being checked.
func TestDependencySubpackagesFromExportData(t *testing.T) {
	t.Parallel()
	analyzers := []*analysis.Analyzer{
		analyzerFor(t, "no-sibling-dependency-imports", ""),
		analyzerFor(t, "single-wiring-package", ""),
	}
	pkgs := ruletest.LoadWithoutDependencySyntax(t.Context(), t, "testdata/exportdata", "./glue", "./redis")
	graph, err := checker.Analyze(analyzers, pkgs, &checker.Options{})
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	var got []string
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			got = append(got, action.Package.PkgPath+": "+diagnostic.Message)
		}
	}
	slices.Sort(got)
	want := []string{
		"example.com/exp/glue: only package main may import more than one dependency subpackage; this package also imports example.com/exp/httpx",
		"example.com/exp/redis: dependency subpackage imports dependency subpackage example.com/exp/postgres; dependency subpackages must not import each other",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("diagnostics mismatch (-want +got):\n%s", diff)
	}
}
