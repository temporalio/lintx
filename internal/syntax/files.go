package syntax

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

// testFileSuffix ends the name of every test file.
const testFileSuffix = "_test.go"

// Handwritten returns the files that are not generated.
func Handwritten(files []*ast.File) []*ast.File {
	kept := make([]*ast.File, 0, len(files))
	for _, file := range files {
		if !ast.IsGenerated(file) {
			kept = append(kept, file)
		}
	}
	return kept
}

// IsTest reports whether the file is a _test.go file.
func IsTest(fset *token.FileSet, file *ast.File) bool {
	return strings.HasSuffix(fset.File(file.Pos()).Name(), testFileSuffix)
}

// Production returns the files that are neither generated nor tests.
func Production(fset *token.FileSet, files []*ast.File) []*ast.File {
	_, production := partition(fset, files)
	return production
}

// TestSupport reports whether a package is test-support code: one of its
// hand-written non-test files imports testing. Only test binaries link such
// a package, and the main of a test binary, which go test writes, parses the
// flags it registers, as it parses those a _test.go file registers.
func TestSupport(fset *token.FileSet, files []*ast.File) bool {
	return slices.ContainsFunc(Production(fset, files), func(file *ast.File) bool {
		return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
			return strings.Trim(spec.Path.Value, "`\"") == testingPath
		})
	})
}

// testingPath is the import path of package testing.
const testingPath = "testing"

// Tests returns the _test.go files that are not generated.
func Tests(fset *token.FileSet, files []*ast.File) []*ast.File {
	tests, _ := partition(fset, files)
	return tests
}

// partition splits the hand-written files into tests and the rest.
func partition(fset *token.FileSet, files []*ast.File) (tests, production []*ast.File) {
	for _, file := range Handwritten(files) {
		if IsTest(fset, file) {
			tests = append(tests, file)
		} else {
			production = append(production, file)
		}
	}
	return tests, production
}

// FuncDecls returns the function and method declarations with bodies in the
// files.
func FuncDecls(files []*ast.File) []*ast.FuncDecl {
	var decls []*ast.FuncDecl
	for _, file := range files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				decls = append(decls, fn)
			}
		}
	}
	return decls
}
