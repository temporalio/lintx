package repoconventions

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// Strings the rules take apart paths and source with.
const (
	slash     = "/"
	dot       = "."
	newline   = "\n"
	blankName = "_"
)

// File names and suffixes the rules look for.
const (
	goSuffix     = ".go"
	testSuffix   = "_test.go"
	goModName    = "go.mod"
	testdataName = "testdata"
)

// analyzer builds an analyzer for a rule that inspects each non-generated
// file.
func analyzer(id, doc string, check func(pass *analysis.Pass, file *ast.File)) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(id),
		Doc:  syntax.Cite(doc, catalog(), id),
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if !syntax.IsGenerated(file) {
					check(pass, file)
				}
			}
			return nil, nil
		},
	}
}

// typeName returns the name of t's named type, looking through one pointer.
// It returns "" for unnamed types.
func typeName(t types.Type) string {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}

// hasPathPrefix reports whether path is prefix or below it.
func hasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+slash)
}

// info returns the catalog entry of a rule.
func info(id string) rule.Info {
	rules := catalog()
	return rules[slices.IndexFunc(rules, func(entry rule.Info) bool { return entry.ID == id })]
}

// isBlank reports whether expr is the blank identifier.
func isBlank(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == blankName
}

// isIdent reports whether expr is the identifier name.
func isIdent(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == name
}
