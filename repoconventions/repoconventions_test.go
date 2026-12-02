package repoconventions_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/ruletest"
	"github.com/temporalio/lintx/repoconventions"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()
	const source = "Temporal convention"
	rules := []rule.Info{
		{ID: "integration-tag-tests-only", Source: source, Summary: "the integration build tag is used only on test files"},
		{ID: "docker-tests-tagged", Source: source, Summary: "a test that needs Docker carries the integration build tag"},
		{ID: "signature-layout", Source: source, Summary: "a split signature has every parameter on one line or one parameter per line"},
		{ID: "rapid-property-tests", Source: source, Summary: "every package with logic over inputs has a pgregory.net/rapid property test"},
		{ID: "time-domain-mixing", Source: source, Summary: "no arithmetic or comparison between logical and physical timestamps"},
		{ID: "shard-addtasks-converted", Source: source, Summary: "ShardContext.AddTasks needs an explicit logical-to-physical conversion"},
		{ID: "skipped-duration-once", Source: source, Summary: "subtract AccumulatedSkippedDuration exactly once per value"},
		{ID: "historical-offset", Source: source, Summary: "convert a historical timestamp with the offset recorded at that time"},
	}
	ruletest.CheckAnalyzers(t, rules, repoconventions.Analyzers, source)
}

func TestSourceRules(t *testing.T) {
	t.Parallel()
	ruletest.RunCasesOnce(t, repoconventions.NewAnalyzers,
		ruletest.Case{Rule: "signature-layout", Patterns: []string{"signature"}},
		ruletest.Case{Rule: "time-domain-mixing", Patterns: []string{"timedomains"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasks"}},
		ruletest.Case{Rule: "shard-addtasks-converted", Patterns: []string{"addtasksreq"}},
		ruletest.Case{Rule: "skipped-duration-once", Patterns: []string{"skippedonce"}},
		ruletest.Case{Rule: "historical-offset", Patterns: []string{"historical"}},
		ruletest.Case{Rule: "time-domain-mixing", Settings: `{"conversions": ["ToPhysical"]}`, Patterns: []string{"timeconverted"}},
	)
}

// directoryCase runs a rule about a package's directory over testdata
// packages, whose findings, some in files the build excludes, cannot all
// carry want comments.
type directoryCase struct {
	rule     string
	settings string
	packages []string
	want     []string
}

// findings runs the case's analyzer and returns its findings, once each, as
// "path/file.go:line: message" with the path below testdata/src.
func (c directoryCase) findings(t *testing.T) []string {
	t.Helper()
	loaded := ruletest.Load(t, ruletest.Environment(os.Environ()), analysistest.TestData(), c.packages...)
	analyzer := ruletest.Analyzer(t, repoconventions.NewAnalyzers, c.settings, c.rule)
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, &checker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(analysistest.TestData(), "src") + string(filepath.Separator)
	var found []string
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatalf("%s: %v", action, action.Err)
		}
		for _, diagnostic := range action.Diagnostics {
			position := action.Package.Fset.Position(diagnostic.Pos)
			found = append(found, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(strings.TrimPrefix(position.Filename, src)), position.Line, diagnostic.Message))
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func TestDirectoryRules(t *testing.T) {
	t.Parallel()
	const integration = "only test files may use the integration build tag"
	const noRapid = "package p has logic but no pgregory.net/rapid property test"
	rapid := []string{"rapid/a", "rapid/b", "rapid/c", "rapid/d", "rapid/e", "rapid/f", "rapid/g", "rapid/h", "rapid/i", "rapid/k", "rapid/excluded"}
	var logic []string
	for _, kind := range []string{"for", "range", "switch", "typeswitch", "select", "inc", "less", "if", "orelse", "wrongname", "glue", "callcheck", "support", "fixed", "method"} {
		logic = append(logic, "rapidlogic/"+kind)
	}
	tests := []directoryCase{
		{rule: "integration-tag-tests-only", packages: []string{"buildtags"}, want: []string{
			"buildtags/integ.go:3: " + integration,
			"buildtags/neg.go:3: " + integration,
		}},
		{rule: "integration-tag-tests-only", settings: `{"tag": "linux"}`, packages: []string{"buildtags"}, want: []string{
			"buildtags/integ.go:3: only test files may use the linux build tag",
			"buildtags/other.go:3: only test files may use the linux build tag",
		}},
		{rule: "docker-tests-tagged", packages: []string{"buildtags"}, want: []string{
			"buildtags/a_test.go:1: this test imports github.com/testcontainers/testcontainers-go, so it needs Docker and must build only with //go:build integration",
			"buildtags/c_test.go:3: this test imports github.com/docker/docker/client, so it needs Docker and must build only with //go:build integration",
		}},
		{rule: "docker-tests-tagged", settings: `{"imports": ["strings"]}`, packages: []string{"buildtags"}, want: []string{
			"buildtags/d_test.go:1: this test imports strings, so it needs Docker and must build only with //go:build integration",
		}},
		{rule: "rapid-property-tests", settings: `{"exclude": ["rapid/g"]}`, packages: rapid, want: []string{
			"rapid/b/b.go:1: " + noRapid,
			"rapid/e/e.go:1: " + noRapid,
			"rapid/excluded/logic_windows.go:3: " + noRapid,
			"rapid/f/f.go:1: " + noRapid,
		}},
		{rule: "rapid-property-tests", packages: []string{"rapid/g"}, want: []string{"rapid/g/g.go:1: " + noRapid}},
		{rule: "rapid-property-tests", packages: logic, want: []string{
			"rapidlogic/callcheck/p.go:1: " + noRapid,
			"rapidlogic/for/p.go:1: " + noRapid,
			"rapidlogic/if/p.go:1: " + noRapid,
			"rapidlogic/inc/p.go:1: " + noRapid,
			"rapidlogic/less/p.go:1: " + noRapid,
			"rapidlogic/method/p.go:1: " + noRapid,
			"rapidlogic/orelse/p.go:1: " + noRapid,
			"rapidlogic/range/p.go:1: " + noRapid,
			"rapidlogic/select/p.go:1: " + noRapid,
			"rapidlogic/switch/p.go:1: " + noRapid,
			"rapidlogic/typeswitch/p.go:1: " + noRapid,
			"rapidlogic/wrongname/p.go:1: " + noRapid,
		}},
	}
	for _, test := range tests {
		t.Run(test.rule+" "+test.settings, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(test.want, test.findings(t)); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
