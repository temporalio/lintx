package hygiene

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// wrap builds an analyzer for a rule of this package that delegates to an
// analyzer from golang.org/x/tools.
func wrap(ruleID, details string, inner *analysis.Analyzer) *analysis.Analyzer {
	analyzer := newAnalyzer(ruleID, details, inner.Run)
	analyzer.Requires = inner.Requires
	analyzer.ResultType = inner.ResultType
	analyzer.FactTypes = inner.FactTypes
	return analyzer
}

func gotoStatements() *analysis.Analyzer {
	return newAnalyzer(gotoID, "Flags every goto statement.", func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Handwritten(pass.Files) {
			ast.Inspect(file, func(node ast.Node) bool {
				if branch, ok := node.(*ast.BranchStmt); ok && branch.Tok == token.GOTO {
					pass.Reportf(branch.Pos(), "goto")
				}
				return true
			})
		}
		return nil, nil
	})
}
