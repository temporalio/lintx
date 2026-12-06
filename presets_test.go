package lintx_test

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/goccy/go-yaml"
	"go.temporal.io/testx/parallelsuite"
)

type presetsSuite struct {
	parallelsuite.Suite[*presetsSuite]
}

func TestPresets(t *testing.T) {
	parallelsuite.Run(t, &presetsSuite{})
}

func (s *presetsSuite) TestDefinitions() {
	paths, err := filepath.Glob("presets/*.yaml")
	s.NoError(err)
	s.NotEmpty(paths, "no preset YAML files found")

	var mu sync.Mutex
	names := make(map[string]string)
	for _, path := range paths {
		s.Run(filepath.Base(path), func(s *presetsSuite) {
			data, err := os.ReadFile(path)
			s.NoError(err)
			var preset struct {
				Name    string   `yaml:"name"`
				Extends []string `yaml:"extends"`
			}
			s.NoError(yaml.Unmarshal(data, &preset))

			s.NotEmpty(strings.TrimSpace(preset.Name), "missing preset name")
			mu.Lock()
			previous, exists := names[preset.Name]
			if !exists {
				names[preset.Name] = path
			}
			mu.Unlock()
			s.False(exists, "preset name %q also used by %s", preset.Name, previous)

			for _, target := range preset.Extends {
				info, err := os.Stat(filepath.Join(filepath.Dir(path), target))
				s.NoError(err, "extends target %q", target)
				s.True(info.Mode().IsRegular(), "extends target %q is not a regular file", target)
			}
		})
	}
}
