package lintx_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
)

type testConventionSuite struct {
	parallelsuite.Suite[*testConventionSuite]
}

func TestEveryTestUsesParallelsuite(t *testing.T) {
	parallelsuite.Run(t, &testConventionSuite{})
}

// TestTopLevelTests fails for a Test function that does not run its body
// through parallelsuite.Run. Fuzz targets, benchmarks and examples are not
// tests of this kind, and the fixtures under testdata are analyzer input.
func (s *testConventionSuite) TestTopLevelTests() {
	var files []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != "." && (name == "testdata" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	s.NoError(err)
	s.NotEmpty(files, "no test files found")

	var offenders []string
	fset := token.NewFileSet()
	for _, file := range files {
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		s.NoError(err)
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !isTestFunc(fn) {
				continue
			}
			if !callsParallelsuiteRun(fn.Body) {
				offenders = append(offenders, file+": "+fn.Name.Name)
			}
		}
	}
	s.Empty(offenders, "each Test function must call parallelsuite.Run; fuzz targets are the only exception")
}

// isTestFunc reports whether fn is TestXxx(t *testing.T).
func isTestFunc(fn *ast.FuncDecl) bool {
	if !strings.HasPrefix(fn.Name.Name, "Test") || len(fn.Type.Params.List) != 1 {
		return false
	}
	star, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "testing" && sel.Sel.Name == "T"
}

func callsParallelsuiteRun(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "parallelsuite" && sel.Sel.Name == "Run" {
			found = true
		}
		return !found
	})
	return found
}
