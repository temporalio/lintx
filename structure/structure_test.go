package structure_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/structure"
)

const complexityID = "nesting-weighted-length"

func TestComplexity(t *testing.T) {
	t.Parallel()
	ruletest.RunCases(t, structure.NewAnalyzers, ruletest.Case{Rule: complexityID, Settings: `{"budget": 5}`, Patterns: []string{"complexity"}})
}

func TestBadFlag(t *testing.T) {
	t.Parallel()
	analyzer := ruletest.Analyzer(t, structure.NewAnalyzers, `{"budget": "large"}`, complexityID)
	results := analysistest.Run(&ignoreErrors{T: t}, analysistest.TestData(), analyzer, "complexity")
	if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag nesting_weighted_length.budget") {
		t.Errorf("results %v, want an error naming the flag", results)
	}
}

// ignoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type ignoreErrors struct{ *testing.T }

func (*ignoreErrors) Errorf(string, ...any) {}

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	const source = "copy-paste detection and weighted line length"
	rules := []rule.Info{
		{ID: complexityID, Source: source, Summary: "every function fits a weighted-line budget in which nested lines cost more"},
	}
	ruletest.CheckAnalyzers(t, rules, structure.Analyzers, source)
}

func TestComplexityUnreadableFile(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", "package x\n\nfunc f() { _ = 1 }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{
		Fset:     fset,
		Files:    []*ast.File{file},
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("gone") },
		Report:   func(analysis.Diagnostic) {},
	}
	_, err = structure.NewAnalyzers()[0].Run(pass)
	if err == nil || !strings.Contains(err.Error(), "reading x.go: gone") {
		t.Errorf("Run() error = %v, want one about reading x.go", err)
	}
}
