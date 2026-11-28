// Package parsedbounds checks fixed indexes into Go string parsing results.
package parsedbounds

import (
	"go/constant"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

// Analyzer detects unguarded constant reads from parsed slices.
var Analyzer = &analysis.Analyzer{
	Name: "parsedbounds",
	Doc:  "guard fixed indexes into parsed input with a length check",
	Requires: []*analysis.Analyzer{
		buildssa.Analyzer,
	},
	Run: runParsedBounds,
}

func runParsedBounds(pass *analysis.Pass) (any, error) {
	result := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA) //nolint:forcetypeassert // Required analyzer result.
	for _, fn := range result.SrcFuncs {
		for _, block := range fn.Blocks {
			for _, instruction := range block.Instrs {
				switch index := instruction.(type) {
				case *ssa.Index:
					checkParsedIndex(pass, block, index.Pos(), index.X, index.Index)
				case *ssa.IndexAddr:
					checkParsedIndex(pass, block, index.Pos(), index.X, index.Index)
				}
			}
		}
	}
	return nil, nil //nolint:nilnil // The analyzer reports diagnostics and has no result value.
}

func checkParsedIndex(pass *analysis.Pass, block *ssa.BasicBlock, pos token.Pos, slice, index ssa.Value) {
	if !pos.IsValid() {
		return
	}
	value, ok := staticInt(index)
	if !ok || value < 0 {
		return
	}
	parsers := parserOrigins(slice)
	if len(parsers) == 0 {
		return
	}
	if parser := unguardedParser(block, slice, value, parsers); parser != "" {
		pass.Reportf(pos, "index %d into %s result needs a length check on every path", value, parser)
	}
}

func staticInt(value ssa.Value) (int64, bool) {
	c, ok := value.(*ssa.Const)
	if !ok || c.Value == nil || c.Value.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(c.Value)
}
