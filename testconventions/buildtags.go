package testconventions

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/setting"
)

type helperBuildTagSettings struct {
	// Pattern matches the base names, without ".go", of test helper files.
	Pattern string `json:"pattern"`
}

func helperBuildTagRule() entry {
	info := rule.Info{
		ID:      "test-helper-build-tag",
		Source:  conventionSource,
		Summary: "a test helper file that isn't _test.go has //go:build test_dep",
	}
	doc := `Flags a test utility file that is not a _test.go file and whose build
constraint does not require the test_dep tag. A test utility file is one
whose base name matches "pattern" and none of whose package-level
declarations is referenced from another non-test file of the package: a
file named like a test helper that production code uses is production code.
By default the pattern matches names with an underscore-separated part
starting with "test", or equal to "harness", "fixture" or "fixtures", such
as testutil.go and cluster_test_harness.go, but not latest.go. A file
that declares func main of package main is a program, such as
find_altered_tests.go, not a test utility.`
	defaults := helperBuildTagSettings{Pattern: `(?i)(^|_)(test\w*|harness|fixtures?)(_|$)`}
	return compiledRule(info, doc, defaults, func(config helperBuildTagSettings) (check, error) {
		pattern, err := regexp.Compile(config.Pattern)
		if err != nil {
			return nil, setting.Invalid("pattern", fmt.Errorf("helper file pattern: %w", err))
		}
		return func(pass *analysis.Pass) {
			sources := sourceFiles(pass)
			for _, source := range sources {
				if source.testCode() || !pattern.MatchString(baseName(source.name)) || usedByProduction(pass, source, sources) ||
					declaresMain(pass, source.file) {
					continue
				}
				pass.Reportf(source.file.Package, "test helper file %s.go needs //go:build %s", baseName(source.name), testBuildTag)
			}
		}, nil
	})
}

// mainName names package main and its func main.
const mainName = "main"

// declaresMain reports whether the file declares func main of package
// main: it is a program, such as a tool named for the tests it finds, not
// a test utility.
func declaresMain(pass *analysis.Pass, file *ast.File) bool {
	return pass.Pkg.Name() == mainName && slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
		fn, ok := decl.(*ast.FuncDecl)
		return ok && fn.Recv == nil && fn.Name.Name == mainName
	})
}

// usedByProduction reports whether another non-test file of the package
// refers to a package-level declaration of the file.
func usedByProduction(pass *analysis.Pass, helper sourceFile, sources []sourceFile) bool {
	declared := packageLevelObjects(pass, helper.file)
	for _, source := range sources {
		if source.testCode() || source.file == helper.file {
			continue
		}
		if refersTo(pass, source.file, declared) {
			return true
		}
	}
	return false
}

// packageLevelObjects returns the functions, methods, types, variables and
// constants a file declares at package level.
func packageLevelObjects(pass *analysis.Pass, file *ast.File) map[types.Object]bool {
	declared := map[types.Object]bool{}
	tokenFile := pass.Fset.File(file.Pos())
	for ident, object := range pass.TypesInfo.Defs {
		if object == nil || pass.Fset.File(ident.Pos()) != tokenFile {
			continue
		}
		if object.Parent() == pass.Pkg.Scope() || isMethod(object) {
			declared[object] = true
		}
	}
	return declared
}

// isMethod reports whether the object is a method.
func isMethod(object types.Object) bool {
	function, ok := object.(*types.Func)
	return ok && function.Signature().Recv() != nil
}

// refersTo reports whether the file uses any of the objects.
func refersTo(pass *analysis.Pass, file *ast.File, objects map[types.Object]bool) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && objects[pass.TypesInfo.Uses[ident]] {
			found = true
		}
		return !found
	})
	return found
}

// testOnlyImports are the import path prefixes of packages only tests use,
// by default.
func testOnlyImports() []string {
	return []string{testingPackage, "github.com/stretchr/testify"}
}

type importsBuildTagSettings struct {
	// Imports are the import path prefixes of test-only packages.
	Imports []string `json:"imports"`
	// Functions are test-only functions, written "path.Name".
	Functions []string `json:"functions"`
}

func importsBuildTagRule() entry {
	info := rule.Info{
		ID:      "test-imports-build-tag",
		Source:  conventionSource,
		Summary: "a file that uses test-only packages but isn't _test.go has //go:build test_dep",
	}
	doc := `The convention: "Test utility files and test-only types use //go:build
test_dep to exclude them from production builds." So only packages a
production binary links are checked: those a main package of the module
imports, directly or through other packages, in files a build without
test_dep compiles. In such a package, in a file that is not a _test.go file
and whose build constraint does not require test_dep, flags imports under
the "imports" prefixes (testing and testify by default) and uses of the
"functions" (quartz.NewMock by default; a failpoint package's injection
functions are others to list). A helper package that only tests and other helpers
import is not flagged: no binary links it, so the tag would exclude
nothing.`
	defaults := importsBuildTagSettings{
		Imports:   testOnlyImports(),
		Functions: []string{quartzPackage + ".NewMock"},
	}
	return simpleRule(info, doc, defaults, func(config importsBuildTagSettings) check {
		links := runcache.New(func() *linkCache { return &linkCache{} })
		return func(pass *analysis.Pass) {
			reportTestOnlyUses(pass, links.Get(pass.Fset), config)
		}
	})
}

// reportTestOnlyUses flags the test-only imports and calls in the
// production files of a package a binary links.
func reportTestOnlyUses(pass *analysis.Pass, links *linkCache, config importsBuildTagSettings) {
	decided := false
	for _, source := range sourceFiles(pass) {
		if source.testCode() {
			continue
		}
		if !decided && !links.linked(pass, filepath.Dir(source.name)) {
			return
		}
		decided = true
		for _, spec := range source.file.Imports {
			if path := importPath(spec); hasPathPrefix(path, config.Imports) {
				pass.Reportf(spec.Pos(), "a file importing %s needs //go:build %s", path, testBuildTag)
			}
		}
		forEachUse(pass, source.file, config.Functions, func(ident *ast.Ident, name string) {
			pass.Reportf(ident.Pos(), "a file using %s needs //go:build %s", name, testBuildTag)
		})
	}
}
