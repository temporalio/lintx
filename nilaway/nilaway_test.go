package nilaway_test

import (
	"go/types"
	"testing"

	"github.com/temporalio/lintx/nilaway"
	"go.uber.org/nilaway/config"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestIncludePkgs(t *testing.T) {
	a := nilaway.Analyzers[0]
	if err := a.Flags.Set("include-pkgs", "included,alsoincluded"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "included", "alsoincluded", "outside")
}

func TestExcludeTestFiles(t *testing.T) {
	flags := &nilaway.Analyzers[0].Flags
	if err := flags.Set("exclude-test-files", "true"); err != nil {
		t.Fatal(err)
	}
	if err := flags.Set("group-error-messages", "true"); err == nil {
		t.Fatal("enabled grouping while test files were excluded")
	}
	result, err := config.Analyzer.Run(&analysis.Pass{
		Analyzer: config.Analyzer,
		Pkg:      types.NewPackage("included", "included"),
	})
	if err != nil {
		t.Fatal(err)
	}
	conf := result.(*config.Config)
	if conf.GroupErrorMessages || !conf.ExcludeTestFiles || conf.PrettyPrint {
		t.Fatalf("unexpected grouping, test exclusion or color settings: %+v", conf)
	}

	if err := flags.Set("exclude-test-files", "false"); err != nil {
		t.Fatal(err)
	}
	if err := flags.Set("group-error-messages", "true"); err != nil {
		t.Fatal(err)
	}
	if err := flags.Set("exclude-test-files", "true"); err == nil {
		t.Fatal("excluded test files while grouping was explicitly enabled")
	}
}
