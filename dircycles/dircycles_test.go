package dircycles

import (
	"os"
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/txtar"
)

type dircyclesSuite struct {
	parallelsuite.Suite[*dircyclesSuite]
}

func TestDirCycles(t *testing.T) {
	parallelsuite.Run(t, &dircyclesSuite{})
}

func (s *dircyclesSuite) TestCheckFindsSiblingCyclesFromSubdirectory() {
	want := []Finding{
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
		s.Run(test.name, func(s *dircyclesSuite) {
			fixture, err := txtar.ParseFile("testdata/cycles.txt")
			s.NoError(err)
			root := s.T().TempDir()
			for _, file := range fixture.Files {
				name := filepath.Join(root, filepath.FromSlash(file.Name))
				s.NoError(os.MkdirAll(filepath.Dir(name), 0o755))
				s.NoError(os.WriteFile(name, file.Data, 0o644))
			}

			env := append(os.Environ(), "GOWORK=off", "GOFLAGS="+test.flags)
			got, err := check(filepath.Join(root, "internal", "a", "worker"), env)
			s.NoError(err)
			s.Equal(want, got)
		})
	}
}
