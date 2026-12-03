package rule_test

import (
	"testing"

	"github.com/temporalio/lintx/internal/rule"
)

func TestMirroringDoesNotShareMirrors(t *testing.T) {
	t.Parallel()
	base := rule.Info{ID: "r", Mirrors: make([]rule.Mirror, 1, 4)}
	a := base.Mirroring(rule.Mirror{Linter: "a"})
	b := base.Mirroring(rule.Mirror{Linter: "b"})
	if a.Mirrors[1].Linter != "a" || b.Mirrors[1].Linter != "b" {
		t.Errorf("Mirroring() shared storage: a = %v, b = %v", a.Mirrors, b.Mirrors)
	}
}
