package repoconventions

import (
	"go/parser"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// ownedFiles returns the Go files the pass owns, sorted by name: those it
// compiles, and those of its package the build excludes, which it reads
// from disk into its file set. Every file is one golangci-lint keys the
// pass's cached results on, so a cached finding is replayed only while its
// file is unchanged. A package and its test variant both own the package's
// files, so a driver that analyzes both reports a file's finding once per
// variant; golangci-lint analyzes one variant of each package, the test
// variant when there is one. Files that cannot be read or parsed are left
// out.
func ownedFiles(pass *analysis.Pass) []parsed {
	var owned []parsed
	for _, file := range pass.Files {
		name := pass.Fset.PositionFor(file.Package, true).Filename
		owned = append(owned, parsed{name: name, file: file, fset: pass.Fset})
	}
	for _, name := range slices.Concat(pass.IgnoredFiles, pass.OtherFiles) {
		if !isGoFile(name) {
			continue
		}
		if file, err := parser.ParseFile(pass.Fset, name, nil, parser.ImportsOnly|parser.ParseComments); err == nil {
			owned = append(owned, parsed{name: name, file: file, fset: pass.Fset})
		}
	}
	slices.SortFunc(owned, func(a, b parsed) int { return strings.Compare(a.name, b.name) })
	return owned
}

// fileAnalyzer returns the analyzer of a rule that decides each owned file
// on its own, reporting at its package clause the message check returns, or
// nothing for "". Its settings, read from the analyzer's flags over
// defaults, are check's.
func fileAnalyzer[S any](id, doc string, defaults S, check func(file parsed, settings S) string) *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(id),
		Doc:  syntax.AnalyzerDoc(info(id), doc),
	}
	settings := setting.Plain(analyzer, defaults)
	analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured S) {
		for _, file := range ownedFiles(pass) {
			if message := check(file, configured); message != "" {
				pass.Report(analysis.Diagnostic{Pos: file.file.Package, Message: message})
			}
		}
	})
	return analyzer
}

// isGoTestFile reports whether the parsed file is a _test.go file.
func isGoTestFile(file parsed) bool {
	return isGoTest(file.name)
}
