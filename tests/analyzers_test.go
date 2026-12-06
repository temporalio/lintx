package tests_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/temporalio/lintx/tests/internal/analyzerregistry"
	"go.temporal.io/testx/parallelsuite"
)

// Update this total deliberately when adding or removing a rule.
const expectedAnalyzerCount = 188

type analyzerExportsSuite struct {
	parallelsuite.Suite[*analyzerExportsSuite]
}

func TestAnalyzerExports(t *testing.T) {
	parallelsuite.Run(t, &analyzerExportsSuite{})
}

func (s *analyzerExportsSuite) TestRegisteredPackages() {
	const root = ".."
	registered := make(map[string]bool)
	for pkg := range analyzerregistry.ByPackage {
		if pkg == analyzerregistry.ModulePath || strings.HasPrefix(pkg, analyzerregistry.ModulePath+"/") {
			registered[pkg] = true
		}
	}

	discovered := make(map[string]bool)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); file != root &&
				(name == "testdata" || name == "internal" || strings.HasPrefix(name, ".") ||
					file == filepath.Join(root, "tests")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if exportsAnalyzer(parsed) {
			dir, err := filepath.Rel(root, filepath.Dir(file))
			if err != nil {
				return err
			}
			pkg := path.Join(analyzerregistry.ModulePath, filepath.ToSlash(dir))
			discovered[pkg] = true
		}
		return nil
	})
	s.Require().NoError(err)
	s.Require().Equal(discovered, registered, "analyzer-exporting packages must match the registry")
}

func exportsAnalyzer(file *ast.File) bool {
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, spec := range decl.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				if name.Name == "Analyzers" || name.Name == "Analyzer" {
					return true
				}
			}
		}
	}
	return false
}

func (s *analyzerExportsSuite) TestUniqueNames() {
	packagesByName := make(map[string]string)
	for pkg, analyzers := range analyzerregistry.ByPackage {
		for _, a := range analyzers {
			previous, exists := packagesByName[a.Name]
			s.Require().False(exists, "analyzer %q exported by both %s and %s", a.Name, previous, pkg)
			packagesByName[a.Name] = pkg
		}
	}
}

func (s *analyzerExportsSuite) TestTotalCount() {
	counts := make(map[string]int, len(analyzerregistry.ByPackage))
	total := 0
	for pkg, analyzers := range analyzerregistry.ByPackage {
		counts[pkg] = len(analyzers)
		total += len(analyzers)
	}
	s.Require().Equal(expectedAnalyzerCount, total, "analyzer counts by package: %v", counts)
}
