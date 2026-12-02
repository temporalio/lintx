package repoconventions

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// integrationTag is the build tag the build-tag rules are about.
const integrationTag = "integration"

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	// The rules about a directory read it from disk, so they check a
	// package whose files the build excludes all; the others skip it.
	return []*analysis.Analyzer{
		integrationTagged(),
		dockerTestsTagged(),
		syntax.WithFiles([]*analysis.Analyzer{signatureLayout()})[0],
		rapidTests(),
		syntax.WithFiles([]*analysis.Analyzer{configured(timeDomains)})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(shardAddTasks)})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(skippedOnce)})[0],
		syntax.WithFiles([]*analysis.Analyzer{configured(historicalOffset)})[0],
	}
}

// configured returns the analyzer build makes with the time-skipping rules'
// settings, which it reads from its flags when it first runs.
func configured(build func(timeSettings) *analysis.Analyzer) *analysis.Analyzer {
	analyzer := build(defaultTime())
	settings := setting.Bind(analyzer, defaultTime(), func(configured timeSettings) (*analysis.Analyzer, error) {
		return build(configured), nil
	})
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		built, err := settings.Get()
		if err != nil {
			return nil, err
		}
		return built.Run(pass)
	}
	return analyzer
}
