package kennedy

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	semanticsID         = "consistent-semantics"
	layerDirectionID    = "layer-direction"
	sameLayerID         = "no-same-layer-imports"
	foundationLoggingID = "foundation-no-logging"
	discoverID          = "discover-interfaces"
	onlyMainExitsID     = "only-main-exits"
)

const (
	source     = "Bill Kennedy, Ardan Labs (Ultimate Go, Service)"
	testSuffix = "_test.go"
	loggerWord = "logger"
)

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: semanticsID, Source: source, Summary: "each type uses value semantics or pointer semantics, never both"},
		{ID: layerDirectionID, Source: source, Summary: "imports go down the layers app, business, foundation, never up"},
		{ID: sameLayerID, Source: source, Summary: "packages in the same layer do not import each other"},
		{ID: foundationLoggingID, Source: source, Summary: "foundation packages do not log"},
		{ID: discoverID, Source: source, Summary: "discover interfaces from concrete code instead of designing them first"},
		{ID: onlyMainExitsID, Source: source, Summary: "only func main shuts the program down"},
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(buildAnalyzers())
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	indexes := runcache.New(func() *moduleIndexes { return &moduleIndexes{} })
	return []*analysis.Analyzer{
		newSemantics(),
		newLayerDirection(),
		newSameLayer(),
		newFoundationLogging(),
		newDiscover(indexes),
		newOnlyMainExits(),
	}
}

// defaultLogging lists the logging packages the rules recognize.
func defaultLogging() []string {
	return []string{
		"log",
		"log/slog",
		"go.uber.org/zap",
		"github.com/sirupsen/logrus",
		"github.com/rs/zerolog",
		"github.com/go-kit/log",
		"go.temporal.io/server/common/log",
	}
}

func matchesPackage(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "`\"")
}

func relativePackage(pass *analysis.Pass, path string) string {
	return rule.ImportPath(path).Within(pass.Module.Path)
}

// callee returns the function or method a call statically calls, or nil.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// isLogger reports whether fn belongs to a logging package or is a method of
// a type whose name contains "logger". The name is the type's own, not its
// package path's: testlogger.TestingT is a test handle, not a logger.
func isLogger(fn *types.Func, logging []string) bool {
	if fn.Pkg() != nil && matchesPackage(fn.Pkg().Path(), logging) {
		return true
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	named := syntax.NamedOf(recv.Type())
	return named != nil && strings.Contains(strings.ToLower(named.Obj().Name()), loggerWord)
}
