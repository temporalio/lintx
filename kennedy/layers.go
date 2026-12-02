package kennedy

import (
	"path"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// layer is one architectural layer.
type layer struct {
	// Name names the layer in findings.
	Name string `json:"name"`
	// Paths match the module-relative paths of the layer's packages.
	Paths []rule.Glob `json:"paths"`
}

// layerSettings configures the rules about layered imports.
type layerSettings struct {
	// Layers lists the layers from the top, which may import every layer
	// below it, to the bottom.
	Layers []layer `json:"layers"`
}

// defaultLayers returns the layers of Kennedy's Service repository.
func defaultLayers() []layer {
	return []layer{
		{Name: "app", Paths: []rule.Glob{"app/**"}},
		{Name: "business", Paths: []rule.Glob{"business/**"}},
		{Name: "foundation", Paths: []rule.Glob{"foundation/**"}},
	}
}

// layerOf returns the index of the first layer a module-relative package path
// belongs to, or -1.
func (s layerSettings) layerOf(rel string) int {
	return slices.IndexFunc(s.Layers, func(l layer) bool { return rule.MatchAny(l.Paths, rel) })
}

// layeredImport is one import by a package in a layer.
type layeredImport struct {
	importer      string
	imported      string
	importerLayer int
	importedLayer int
	report        func(format string, args ...any)
}

// eachLayeredImport calls visit for every import in the package's source
// files when the package is in a layer.
func (s layerSettings) eachLayeredImport(pass *analysis.Pass, visit func(layeredImport)) {
	importer := relativePackage(pass, pass.Pkg.Path())
	importerLayer := s.layerOf(importer)
	if importerLayer < 0 {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			imported := relativePackage(pass, importPath(spec))
			visit(layeredImport{
				importer:      importer,
				imported:      imported,
				importerLayer: importerLayer,
				importedLayer: s.layerOf(imported),
				report:        func(format string, args ...any) { pass.Reportf(spec.Pos(), format, args...) },
			})
		}
	}
}

func newLayerDirection() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(layerDirectionID),
		Doc: syntax.Cite("imports go down the layers app, business, foundation, never up\n\n"+
			"Flags an import, in non-test files, of a package in a layer above the importing "+
			"package's layer. Layers come from the \"layers\" setting: a list from top to bottom of "+
			"{\"name\", \"paths\"} where paths are globs over module-relative package paths, by "+
			"default app/**, business/** and foundation/**.", catalog(), layerDirectionID),
	}
	configured := setting.Plain(analyzer, layerSettings{Layers: defaultLayers()}, nil)
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings layerSettings) {
		settings.eachLayeredImport(pass, func(imp layeredImport) {
			if imp.importedLayer >= 0 && imp.importedLayer < imp.importerLayer {
				imp.report("%s, in layer %s, imports %s from the higher layer %s",
					imp.importer, settings.Layers[imp.importerLayer].Name, imp.imported, settings.Layers[imp.importedLayer].Name)
			}
		})
	})
	return analyzer
}

func newSameLayer() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(sameLayerID),
		Doc: syntax.Cite("packages in the same layer do not import each other\n\n"+
			"Flags an import, in non-test files, of a different package in the same layer whose "+
			"module-relative path has the same parent directory. Layers are configured as for "+
			"layer-direction.", catalog(), sameLayerID),
	}
	configured := setting.Plain(analyzer, layerSettings{Layers: defaultLayers()}, nil)
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings layerSettings) {
		settings.eachLayeredImport(pass, func(imp layeredImport) {
			if imp.importedLayer == imp.importerLayer && path.Dir(imp.imported) == path.Dir(imp.importer) {
				imp.report("%s imports %s from the same level of layer %s; packages in one layer must not import each other",
					imp.importer, imp.imported, settings.Layers[imp.importerLayer].Name)
			}
		})
	})
	return analyzer
}

// foundationSettings configures foundation-no-logging.
type foundationSettings struct {
	// Layers are configured as for the other layer rules.
	Layers []layer `json:"layers"`
	// Foundation names the layer that must not log.
	Foundation string `json:"foundation"`
	// Logging lists the import paths, and path prefixes, of logging packages.
	Logging []string `json:"logging"`
}

func newFoundationLogging() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(foundationLoggingID),
		Doc: syntax.Cite("foundation packages do not log\n\n"+
			"In packages of the layer named by the \"foundation\" setting (default \"foundation\"), "+
			"flags non-test imports of logging packages: those listed in the \"logging\" setting and "+
			"their subpackages, by default log, log/slog, zap, logrus, zerolog, go-kit/log and "+
			"Temporal's server log package.", catalog(), foundationLoggingID),
	}
	configured := setting.Plain(analyzer, foundationSettings{Layers: defaultLayers(), Foundation: "foundation", Logging: defaultLogging()}, nil)
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings foundationSettings) {
		layers := layerSettings{Layers: settings.Layers}
		layers.eachLayeredImport(pass, func(imp layeredImport) {
			if layers.Layers[imp.importerLayer].Name == settings.Foundation && matchesPackage(imp.imported, settings.Logging) {
				imp.report("foundation package imports logging package %s; foundation packages must not log", imp.imported)
			}
		})
	})
	return analyzer
}
