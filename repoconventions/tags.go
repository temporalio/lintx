package repoconventions

import (
	"go/parser"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// buildTagSettings configures the build-tag rules.
type buildTagSettings struct {
	// Tag is the build tag the rule is about.
	Tag string `json:"tag"`
	// Imports are import paths, matched with everything below them, that
	// mark a file as needing the tag.
	Imports []string `json:"imports"`
}

// importsAny returns the first import path at or below one of the
// prefixes, or "".
func (p parsed) importsAny(prefixes []string) string {
	for _, imported := range p.importPaths() {
		if slices.ContainsFunc(prefixes, func(prefix string) bool { return hasPathPrefix(imported, prefix) }) {
			return imported
		}
	}
	return ""
}

// integrationTagDoc explains what idIntegrationTag flags.
const integrationTagDoc = "Flags every Go file in the package's directory that is not a _test.go file and whose //go:build " +
	"constraint mentions the tag (setting tag, default integration), at its package clause. The directory is read from " +
	"disk, so files the build excludes are checked too; files that do not parse are skipped."

// integrationTagged returns rule 91's analyzer.
func integrationTagged() *analysis.Analyzer {
	return directoryAnalyzer(idIntegrationTag, integrationTagDoc, buildTagSettings{Tag: integrationTag},
		func(dir directoryFiles, settings buildTagSettings) []directoryFinding {
			var findings []directoryFinding
			for _, file := range dir.parse(func(name string) bool { return !isGoTest(name) }, parser.ImportsOnly) {
				if mentionsTag(file.buildConstraint(), settings.Tag) {
					findings = append(findings, directoryFinding{file: file.name, message: "only test files may use the " + settings.Tag + " build tag"})
				}
			}
			return findings
		})
}

// dockerTestsDoc explains what idDockerTestsTagged flags.
const dockerTestsDoc = "Flags every _test.go file in the package's directory that imports a package at or below one of " +
	"the imports (setting imports, default github.com/testcontainers/testcontainers-go, github.com/ory/dockertest, " +
	"github.com/docker/docker and github.com/fsouza/go-dockerclient) and whose //go:build constraint can be satisfied " +
	"without the tag (setting tag, default integration), at its package clause. The directory is read from disk, so " +
	"files the build excludes are checked too; files that do not parse are skipped."

// dockerTestsTagged returns rule 92's analyzer.
func dockerTestsTagged() *analysis.Analyzer {
	defaults := buildTagSettings{Tag: integrationTag, Imports: []string{
		"github.com/testcontainers/testcontainers-go", "github.com/ory/dockertest",
		"github.com/docker/docker", "github.com/fsouza/go-dockerclient",
	}}
	return directoryAnalyzer(idDockerTestsTagged, dockerTestsDoc, defaults,
		func(dir directoryFiles, settings buildTagSettings) []directoryFinding {
			var findings []directoryFinding
			for _, file := range dir.parse(isGoTest, parser.ImportsOnly) {
				imported := file.importsAny(settings.Imports)
				if imported != "" && !requiresTag(file.buildConstraint(), settings.Tag) {
					findings = append(findings, directoryFinding{
						file:    file.name,
						message: "this test imports " + imported + ", so it needs Docker and must build only with //go:build " + settings.Tag,
					})
				}
			}
			return findings
		})
}
