package ruletest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/internal/rule"
)

// CheckMirrors checks that each rule that mirrors another linter's check
// honours that linter's suppression comments. For each such rule, the
// rule's analyzer from build runs over the testdata package
// mirrors/<rule ID>, and the packages below it, which must suppress a
// finding with a //nolint comment naming the rule's first mirrored linter
// and keep another, marked with a want comment. A rule without a fixture
// fails the test. It checks the package's table of mirrors too, as
// [CheckMirrorsTable] does.
func CheckMirrors(t *testing.T, build Build, rules []rule.Info) {
	t.Helper()
	CheckMirrorsTable(t, rules)
	for _, info := range rules {
		if len(info.Mirrors) > 0 {
			t.Run(info.ID, func(t *testing.T) {
				t.Parallel()
				checkFixture(t, build, info)
			})
		}
	}
}

// CheckMirrorsTable checks a package's table of mirrors: no rule is listed
// twice, where one entry would hide the other's mirrors; every mirror names
// a linter; and a mirror of staticcheck or revive names the check, as their
// comments do.
func CheckMirrorsTable(t Reporter, rules []rule.Info) {
	t.Helper()
	seen := map[string]bool{}
	for _, info := range rules {
		if seen[info.ID] {
			t.Errorf("rule %s is listed twice", info.ID)
		}
		seen[info.ID] = true
		for _, mirror := range info.Mirrors {
			needsCheck := mirror.Linter == rule.Staticcheck || mirror.Linter == rule.Revive
			if mirror.Linter == "" || needsCheck && mirror.Check == "" {
				t.Errorf("rule %s has an incomplete mirror %+v", info.ID, mirror)
			}
		}
	}
}

// checkFixture runs the rule's analyzer over its fixture.
func checkFixture(t *testing.T, build Build, info rule.Info) {
	t.Helper()
	pattern := filepath.Join("mirrors", info.ID)
	var source strings.Builder
	err := filepath.WalkDir(filepath.Join(analysistest.TestData(), "src", pattern), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(name)
		source.Write(content)
		return err
	})
	if err != nil {
		t.Fatalf("rule %s mirrors %v but has no fixture: %v", info.ID, info.Mirrors, err)
	}
	for _, want := range []string{"//nolint:" + info.Mirrors[0].Linter, "// want"} {
		if !strings.Contains(source.String(), want) {
			t.Fatalf("the fixture of %s has no %q", info.ID, want)
		}
	}
	analysistest.Run(t, analysistest.TestData(), Analyzer(t, build, "", info.ID), filepath.ToSlash(pattern)+"/...")
}
