package repoconventions

import (
	"go/ast"
	"go/parser"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// directoryFiles are the Go files of the directory of the package being
// checked, read from disk: files the build excludes, such as those of
// another operating system or behind a build tag, are among them.
type directoryFiles struct {
	// dir is the directory.
	dir string
	// path is the directory's path relative to the module root, or the
	// package's import path outside a module.
	path string
	// files reads the directory.
	files fs.FS
	// names are the directory's regular .go files, sorted.
	names []string
}

// directoryFinding is a finding at the package clause of a file of the
// directory.
type directoryFinding struct {
	file    string
	message string
}

// readDirectory returns the Go files of the directory of the pass's
// package. It reports false when the package has no file or the directory
// cannot be read.
func readDirectory(pass *analysis.Pass) (directoryFiles, bool) {
	var first string
	switch {
	case len(pass.Files) > 0:
		first = pass.Fset.PositionFor(pass.Files[0].Package, true).Filename
	case len(pass.IgnoredFiles) > 0:
		first = pass.IgnoredFiles[0]
	default:
		return directoryFiles{}, false
	}
	dir := filepath.Dir(first)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return directoryFiles{}, false
	}
	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && isGoFile(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	modulePath := ""
	if pass.Module != nil {
		modulePath = pass.Module.Path
	}
	path := rule.ImportPath(strings.TrimSuffix(pass.Pkg.Path(), "_test")).Within(modulePath)
	return directoryFiles{dir: dir, path: path, files: os.DirFS(dir), names: names}, true
}

// parse returns the directory's files that keep accepts, parsed in mode,
// leaving out those that cannot be read or parsed.
func (d directoryFiles) parse(keep func(name string) bool, mode parser.Mode) []parsed {
	var result []parsed
	for _, name := range d.names {
		if !keep(name) {
			continue
		}
		if file, ok := parseFile(d.files, name, mode); ok {
			result = append(result, file)
		}
	}
	return result
}

// directory returns the directory's non-generated files, parsed, split
// into tests and the rest.
func (d directoryFiles) directory() directory {
	current := directory{path: d.path}
	for _, file := range d.parse(func(string) bool { return true }, 0) {
		if ast.IsGenerated(file.file) {
			continue
		}
		if isGoTest(file.name) {
			current.tests = append(current.tests, file)
		} else {
			current.code = append(current.code, file)
		}
	}
	return current
}

// report reports a finding at the package clause of its file: the pass's
// own syntax of the file, or the file parsed again into the pass's file set
// when the pass does not have it, as for a file the build excludes.
func (d directoryFiles) report(pass *analysis.Pass, finding directoryFinding) {
	name := filepath.Join(d.dir, finding.file)
	index := slices.IndexFunc(pass.Files, func(file *ast.File) bool {
		return pass.Fset.PositionFor(file.Package, true).Filename == name
	})
	if index >= 0 {
		pass.Report(analysis.Diagnostic{Pos: pass.Files[index].Package, Message: finding.message})
		return
	}
	file, err := parser.ParseFile(pass.Fset, name, nil, parser.PackageClauseOnly)
	if err != nil {
		return
	}
	pass.Report(analysis.Diagnostic{Pos: file.Package, Message: finding.message})
}

// directoryAnalyzer returns the analyzer of a rule about the files of a
// package's directory, whose settings, read from the analyzer's flags over
// defaults, check takes.
func directoryAnalyzer[S any](id, doc string, defaults S, check func(directoryFiles, S) []directoryFinding) *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(id),
		Doc:  syntax.AnalyzerDoc(info(id), doc),
	}
	settings := setting.Plain(analyzer, defaults, nil)
	analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured S) {
		dir, ok := readDirectory(pass)
		if !ok {
			return
		}
		for _, finding := range check(dir, configured) {
			dir.report(pass, finding)
		}
	})
	return analyzer
}
