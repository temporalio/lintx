package lintx_test

import (
	"testing"

	"github.com/temporalio/lintx/errortype"
	"github.com/temporalio/lintx/nilaway"
	"github.com/temporalio/lintx/workflowcheck"
	"golang.org/x/tools/go/analysis"
)

func TestAnalyzerExports(t *testing.T) {
	type setting struct{ name, def, value string }
	tests := []struct {
		name      string
		analyzers []*analysis.Analyzer
		flags     []setting
	}{
		{"errortype", errortype.Analyzers, []setting{
			{"style-check", "false", "true"},
		}},
		{"nilaway", nilaway.Analyzers, []setting{
			{"exclude-file-docstrings", "", "Generated,Do not edit"},
			{"exclude-pkgs", "", "example.com/ignored,example.org/ignored"},
			{"include-pkgs", "", "example.com,example.org"},
			{"experimental-anonymous-function", "false", "true"},
			{"experimental-struct-init", "false", "true"},
			{"group-error-messages", "true", "false"},
			{"exclude-test-files", "false", "true"},
		}},
		{"workflowcheck", workflowcheck.Analyzers, []setting{
			{"decls", "", `{"time.Now":false}`},
			{"skip", "", `generated\.go$`},
		}},
	}
	var all []*analysis.Analyzer
	for _, tt := range tests {
		if len(tt.analyzers) != 1 || tt.analyzers[0] == nil || tt.analyzers[0].Name != tt.name {
			t.Fatalf("expected one analyzer named %q, got %v", tt.name, tt.analyzers)
		}
		all = append(all, tt.analyzers...)
	}
	if err := analysis.Validate(all); err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := &tt.analyzers[0].Flags
			for _, want := range tt.flags {
				f := flags.Lookup(want.name)
				if f == nil || f.DefValue != want.def {
					t.Fatalf("expected flag %q with default %q, got %+v", want.name, want.def, f)
				}
				if err := flags.Set(want.name, want.value); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
