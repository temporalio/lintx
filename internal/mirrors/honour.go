package mirrors

import (
	"go/ast"
	"go/token"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
)

// Honour makes the analyzer of the rule drop each finding that a
// suppression comment written for a check the rule mirrors covers, and
// returns the analyzer. A rule that mirrors nothing is left as it is. A
// diagnostic whose category [Category] made names the checks that report
// it; it is dropped only when the comments silence each of them.
func Honour(analyzer *analysis.Analyzer, info rule.Info) *analysis.Analyzer {
	if len(info.Mirrors) == 0 {
		return analyzer
	}
	catalog := []rule.Info{info}
	run := analyzer.Run
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		report := pass.Report
		directives := fileDirectives(pass, catalog)
		pass.Report = func(diagnostic analysis.Diagnostic) {
			position := positionIn(pass.Fset)(diagnostic.Pos)
			finding := Finding{RuleID: info.ID, Pos: position, Mirrors: ParseCategory(diagnostic.Category)}
			if !Suppressed(finding, directives(diagnostic.Pos)) {
				report(diagnostic)
			}
		}
		defer func() { pass.Report = report }()
		return run(pass)
	}
	return analyzer
}

// fileDirectives returns a function giving the borrowed directives of the
// pass's file that holds a position, worked out once per file.
func fileDirectives(pass *analysis.Pass, catalog []rule.Info) func(token.Pos) []Directive {
	var mu sync.Mutex
	byFile := map[*ast.File][]Directive{}
	return func(pos token.Pos) []Directive {
		for _, file := range pass.Files {
			if file.FileStart > pos || pos > file.FileEnd {
				continue
			}
			mu.Lock()
			defer mu.Unlock()
			directives, ok := byFile[file]
			if !ok {
				directives = BorrowedDirectives(pass.Fset, file, catalog, positionIn(pass.Fset))
				byFile[file] = directives
			}
			return directives
		}
		return nil
	}
}

// positionIn converts a position in fset into a Position.
func positionIn(fset *token.FileSet) func(token.Pos) Position {
	return func(pos token.Pos) Position {
		position := fset.Position(pos)
		return Position{File: position.Filename, Line: position.Line, Column: position.Column}
	}
}

// HonourAll applies [Honour] to each analyzer of a rule package, given the
// package's rules, and returns the analyzers. An analyzer is matched to the
// rule it is named after.
func HonourAll(analyzers []*analysis.Analyzer, rules []rule.Info) []*analysis.Analyzer {
	for _, info := range rules {
		for _, analyzer := range analyzers {
			if analyzer.Name == rule.AnalyzerName(info.ID) {
				Honour(analyzer, info)
			}
		}
	}
	return analyzers
}
