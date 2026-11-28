package dircycles_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/temporalio/lintx/dircycles"
	"golang.org/x/tools/txtar"
)

func TestCheckFindsSiblingCyclesFromSubdirectory(t *testing.T) {
	t.Setenv("GOWORK", "off")

	fixture, err := txtar.ParseFile("testdata/cycles.txt")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, file := range fixture.Files {
		name := filepath.Join(root, filepath.FromSlash(file.Name))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, file.Data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	want := []dircycles.Finding{
		{From: "hidden/a", To: "hidden/b", Importer: "hidden/a/worker", Imported: "hidden/b/_support/client"},
		{From: "hidden/b", To: "hidden/a", Importer: "hidden/b/server", Imported: "hidden/a/_support/model"},
		{From: "internal/a", To: "internal/b", Importer: "internal/a/worker", Imported: "internal/b/client"},
		{From: "internal/b", To: "internal/a", Importer: "internal/b/server", Imported: "internal/a/model"},
		{From: "internal/c", To: "internal/d", Importer: "internal/c/worker", Imported: "internal/d/api"},
		{From: "internal/d", To: "internal/e", Importer: "internal/d/worker", Imported: "internal/e/api"},
		{From: "internal/e", To: "internal/c", Importer: "internal/e/worker", Imported: "internal/c/api"},
	}
	for _, test := range []struct {
		name, flags string
	}{
		{name: "default module file"},
		{name: "alternate module file", flags: "-modfile=../../../alternate.mod"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("GOFLAGS", test.flags)
			got, err := dircycles.Check(filepath.Join(root, "internal", "a", "worker"))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("findings = %+v, want %+v", got, want)
			}
		})
	}
}
