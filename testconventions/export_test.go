package testconventions

import "github.com/temporalio/lintx/internal/rule"

// NewAnalyzers returns a new copy of the package's analyzers, whose flags a
// test may set.
var NewAnalyzers = newAnalyzers

// Rules returns the rules the analyzers implement, in order.
func Rules() []rule.Info {
	definitions := definitions()
	infos := make([]rule.Info, 0, len(definitions))
	for _, definition := range definitions {
		infos = append(infos, definition.info)
	}
	return infos
}
