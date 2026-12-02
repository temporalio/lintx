// Package specificerror reports tests that assert only that a rejection happened.
// A test whose only checks on an error are Error, NotNil or NotEmpty passes for
// any rejection, including the wrong one. The analyzer treats other uses of the
// same value as evidence that the test checks it, except for presence and size checks
// such as NoError, Nil, Empty and Len.
package specificerror

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/presence"
)

// Analyzer reports rejection results asserted only for presence.
var Analyzer = &analysis.Analyzer{
	Name: "specificerror",
	Doc:  "report tests that only assert the presence of an error",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				checkFunc(pass, fn.Body)
			}
		}
	}
	return nil, nil //nolint:nilnil // The analyzer reports diagnostics and has no result value.
}

// checkFunc reports weak assertions whose checked value has no identifying use,
// including in literal callbacks.
func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	for _, a := range presence.Unspecific(pass.TypesInfo, body) {
		pass.Reportf(a.Call.Pos(), "%s only checks that a rejection occurred. Check the expected error with ErrorIs, ErrorAs, or EqualError", a.Name)
	}
}
