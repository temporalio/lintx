package repoconventions

import (
	"slices"

	"golang.org/x/tools/go/analysis"
)

// integrationSettings configures the integration-tag rule.
type integrationSettings struct {
	// Tag is the build tag the rule is about.
	Tag string `json:"tag"`
}

// dockerSettings configures the Docker test rule.
type dockerSettings struct {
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
const integrationTagDoc = "Flags every Go file of the package that is not a _test.go file and whose build " +
	"constraint mentions the tag (setting tag, default integration), at its package clause. Files the build excludes " +
	"are checked too, in a package that has other files; golangci-lint loads no directory whose files the build excludes " +
	"all, so those are not checked. Files that do not parse are skipped. " + buildConstraintDoc

// integrationTagged returns the integration-tag rule's analyzer.
func integrationTagged() *analysis.Analyzer {
	return fileAnalyzer(idIntegrationTag, integrationTagDoc, integrationSettings{Tag: integrationTag},
		func(file parsed, settings integrationSettings) string {
			if isGoTestFile(file) || !mentionsTag(file.buildConstraint(), settings.Tag) {
				return ""
			}
			return "only test files may use the " + settings.Tag + " build tag"
		})
}

// dockerTestsDoc explains what idDockerTestsTagged flags.
const dockerTestsDoc = "Flags every _test.go file of the package that imports a package at or below one of " +
	"the imports (setting imports, default github.com/testcontainers/testcontainers-go, github.com/ory/dockertest, " +
	"github.com/docker/docker and github.com/fsouza/go-dockerclient) and whose build constraint can be satisfied " +
	"without the tag (setting tag, default integration), at its package clause. Files the build excludes are checked " +
	"too, in a package that has other files; golangci-lint loads no directory whose files the build excludes all, " +
	"so those are not checked. Files that do not parse are skipped. " + buildConstraintDoc

// buildConstraintDoc says which lines make a file's build constraint.
const buildConstraintDoc = "A file's build constraint is the one the go command applies: its //go:build line, or " +
	"without one its // +build lines ANDed together, counting only those a blank line separates from the package clause."

// dockerTestsTagged returns the Docker test rule's analyzer.
func dockerTestsTagged() *analysis.Analyzer {
	defaults := dockerSettings{Tag: integrationTag, Imports: []string{
		"github.com/testcontainers/testcontainers-go", "github.com/ory/dockertest",
		"github.com/docker/docker", "github.com/fsouza/go-dockerclient",
	}}
	return fileAnalyzer(idDockerTestsTagged, dockerTestsDoc, defaults,
		func(file parsed, settings dockerSettings) string {
			if !isGoTestFile(file) {
				return ""
			}
			imported := file.importsAny(settings.Imports)
			if imported == "" || requiresTag(file.buildConstraint(), settings.Tag) {
				return ""
			}
			return "this test imports " + imported + ", so it needs Docker and must build only with //go:build " + settings.Tag
		})
}
