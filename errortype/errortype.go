// Package errortype reports inconsistent pointer and value use of error types.
package errortype

import (
	"flag"

	"fillmore-labs.com/errortype/analyzer"
	"fillmore-labs.com/errortype/detect"
	"golang.org/x/tools/go/analysis"
)

// Analyzers contains the errortype analyzer.
var Analyzers = []*analysis.Analyzer{newAnalyzer()}

func newAnalyzer() *analysis.Analyzer {
	a := analyzer.New(
		analyzer.WithDetectTypes(detect.Analyzer),
		analyzer.WithStyleCheck(false),
	)
	style := a.Flags.Lookup("style-check")
	a.Flags = flag.FlagSet{}
	a.Flags.Var(style.Value, style.Name, style.Usage)
	return a
}
