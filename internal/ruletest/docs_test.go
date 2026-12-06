package ruletest

import (
	"os"
	"path/filepath"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
)

func (s *ruletestSuite) TestCheckPackageDoc(parallelsuite.Sequential) {
	t := s.T()
	dir := t.TempDir()
	t.Chdir(dir)
	write := func(text string) {
		if err := os.WriteFile(filepath.Join(dir, "doc.go"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	analyzers := []*analysis.Analyzer{{Name: "a", Doc: "does a\n\nmore"}, {Name: "b", Doc: "does b"}}
	write("// Package p checks.\n//\n// Its analyzers:\n//\n//   - a: does a\n//   - b: does b\npackage p\n")
	CheckPackageDoc(t, analyzers)
	write("// Package p checks.\n//\n//   - b: does b\npackage p\n")
	if got := record(func(r Reporter) { CheckPackageDoc(r, analyzers) }); len(got.errors) != 1 {
		t.Errorf("a list that lacks an analyzer: errors %q, want one", got.errors)
	}
	write("package p\n")
	if got := record(func(r Reporter) { CheckPackageDoc(r, analyzers) }); !got.fatal {
		t.Errorf("no package comment: errors %q, want a fatal failure", got.errors)
	}
}
