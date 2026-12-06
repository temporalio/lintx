package lintx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

func TestPresets(t *testing.T) {
	paths, err := filepath.Glob("presets/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no preset YAML files found")
	}

	names := make(map[string]string)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var preset struct {
				Name    string   `yaml:"name"`
				Extends []string `yaml:"extends"`
			}
			if err := yaml.Unmarshal(data, &preset); err != nil {
				t.Fatal(err)
			}

			if strings.TrimSpace(preset.Name) == "" {
				t.Error("missing preset name")
			} else if previous, ok := names[preset.Name]; ok {
				t.Errorf("preset name %q also used by %s", preset.Name, previous)
			} else {
				names[preset.Name] = path
			}

			for _, target := range preset.Extends {
				info, err := os.Stat(filepath.Join(filepath.Dir(path), target))
				if err != nil {
					t.Errorf("extends target %q: %v", target, err)
				} else if !info.Mode().IsRegular() {
					t.Errorf("extends target %q is not a regular file", target)
				}
			}
		})
	}
}
