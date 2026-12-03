package rule_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/rule"
)

func TestGlobMatch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		glob string
		name string
		want bool
	}{
		{glob: "a/b.go", name: "a/b.go", want: true},
		{glob: "a/b.go", name: "a/c.go", want: false},
		{glob: "a/*.go", name: "a/b.go", want: true},
		{glob: "a/*.go", name: "a/b/c.go", want: false},
		{glob: "**", name: "a/b/c.go", want: true},
		{glob: "**/c.go", name: "c.go", want: true},
		{glob: "**/c.go", name: "a/b/c.go", want: true},
		{glob: "a/**", name: "a", want: true},
		{glob: "a/**/d", name: "a/b/c/d", want: true},
		{glob: "a/**/d", name: "a/b/c/e", want: false},
		{glob: "a/b", name: "a", want: false},
		{glob: "a", name: "a/b", want: false},
		{glob: "[", name: "[", want: false},
	}
	for _, test := range tests {
		t.Run(test.glob+" "+test.name, func(t *testing.T) {
			t.Parallel()
			if got := rule.Glob(test.glob).Match(test.name); got != test.want {
				t.Errorf("Glob(%q).Match(%q) = %v, want %v", test.glob, test.name, got, test.want)
			}
		})
	}
}

func TestMatchAny(t *testing.T) {
	t.Parallel()
	globs := []rule.Glob{"a/*", "b/**"}
	for name, want := range map[string]bool{"a/x": true, "b/x/y": true, "c/x": false} {
		if got := rule.MatchAny(globs, name); got != want {
			t.Errorf("MatchAny(%q, %q) = %v, want %v", globs, name, got, want)
		}
	}
}

func TestGlobValidate(t *testing.T) {
	t.Parallel()
	for glob, valid := range map[string]bool{"a/**/b*": true, "**": true, "a/[b": false, "[": false} {
		if err := rule.Glob(glob).Validate(); (err == nil) != valid {
			t.Errorf("Glob(%q).Validate() = %v, want valid %v", glob, err, valid)
		}
	}
}
