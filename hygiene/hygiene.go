package hygiene

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// source is the attribution shared by every rule in the package.
const source = "general Go hygiene"

// The IDs of the package's rules.
const (
	gotoID            = "no-goto"
	markerCommentsID  = "marker-comments"
	repeatedStringsID = "repeated-strings"
	selectDoneID      = "select-done"
	goroutineSendID   = "goroutine-send"
	lockBlockingID    = "lock-blocking"
	lockOrderID       = "lock-order"
	blackBoxTestsID   = "black-box-tests"
	testPortsID       = "test-ports"
	testPathsID       = "test-paths"
	benchmarkLoopID   = "benchmark-loop"
)

// rules describes the package's rules.
func rules() []rule.Info {
	// mirrors are the checks of other linters a rule reimplements, whose
	// suppression comments suppress it too.
	rules := []struct {
		id, summary string
		mirrors     []rule.Mirror
	}{
		{gotoID, "no goto", nil},
		{markerCommentsID, "no XXX, HACK or BUG markers in comments", []rule.Mirror{rule.Whole("godox")}},
		{repeatedStringsID, "no string literal repeated three or more times in a package", []rule.Mirror{rule.Whole("goconst")}},
		{selectDoneID, "every blocking select also waits on ctx.Done()", nil},
		{goroutineSendID, "goroutines send on buffered channels or select on ctx.Done()", nil},
		{lockBlockingID, "no lock held across a blocking call", nil},
		{lockOrderID, "functions taking several locks document the lock order", nil},
		{blackBoxTestsID, "black-box tests use an external _test package", []rule.Mirror{rule.Whole("testpackage")}},
		{testPortsID, "no hardcoded ports in tests", nil},
		{testPathsID, "no hardcoded or hand-made temporary paths in tests", []rule.Mirror{rule.Whole("usetesting")}},
		{benchmarkLoopID, "benchmarks use b.Loop() or reset the timer correctly", nil},
	}
	infos := make([]rule.Info, 0, len(rules))
	for _, entry := range rules {
		infos = append(infos, rule.Info{ID: entry.id, Source: source, Summary: entry.summary}.Mirroring(entry.mirrors...))
	}
	return infos
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), rules()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		gotoStatements(),
		markerComments(),
		repeatedStrings(),
		selectDone(),
		goroutineSend(),
		lockBlocking(),
		lockOrder(),
		blackBoxTests(),
		testPorts(),
		testPaths(),
		benchmarkLoop(),
	}
}

// info returns the catalog entry for a rule of this package.
func info(ruleID string) rule.Info {
	byID := map[string]rule.Info{}
	for _, entry := range rules() {
		byID[entry.ID] = entry
	}
	return byID[ruleID]
}

// newAnalyzer builds an analyzer for a rule of this package. The analyzer's
// documentation starts with the rule's summary.
func newAnalyzer(ruleID, details string, run func(*analysis.Pass) (any, error)) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(ruleID),
		Doc:  syntax.AnalyzerDoc(info(ruleID), details),
		Run:  run,
	}
}
