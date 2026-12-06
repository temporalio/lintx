// Package nilaway reports possible nil panics using Uber's NilAway analyzer.
package nilaway

import (
	"errors"
	"strconv"

	upstream "go.uber.org/nilaway"
	"go.uber.org/nilaway/config"
	"golang.org/x/tools/go/analysis"
)

// Analyzers contains the NilAway analyzer.
var Analyzers = []*analysis.Analyzer{newAnalyzer()}

func newAnalyzer() *analysis.Analyzer {
	a := *upstream.Analyzer
	flags := &config.Analyzer.Flags
	if err := flags.Set(config.PrettyPrintFlag, "false"); err != nil {
		panic(err)
	}

	// NilAway's dependencies read these shared flags before the top-level run.
	for _, name := range []string{
		config.ExcludeFileDocStringsFlag,
		config.ExcludePkgsFlag,
		config.IncludePkgsFlag,
		config.ExperimentalAnonymousFunctionFlag,
		config.ExperimentalStructInitEnableFlag,
	} {
		f := flags.Lookup(name)
		a.Flags.Var(f.Value, f.Name, f.Usage)
	}

	exclude := flags.Lookup(config.ExcludeTestFilesFlag)
	group := flags.Lookup(config.GroupErrorMessagesFlag)
	excludeTests := &boolFlag{}
	groupErrors := &boolFlag{value: true}
	groupExplicit := false
	// A group led by a test file can hide diagnostics from other files when
	// golangci-lint runs the test variant of a package.
	set := func(excludeTests, groupErrors, explicit bool) error {
		if excludeTests && groupErrors && explicit {
			return errors.New("exclude-test-files and group-error-messages together hide reports outside tests; turn off one of them")
		}
		if err := group.Value.Set(strconv.FormatBool(groupErrors && !excludeTests)); err != nil {
			return err
		}
		return exclude.Value.Set(strconv.FormatBool(excludeTests))
	}
	excludeTests.set = func(value bool) error {
		return set(value, groupErrors.value, groupExplicit)
	}
	groupErrors.set = func(value bool) error {
		if err := set(excludeTests.value, value, true); err != nil {
			return err
		}
		groupExplicit = true
		return nil
	}
	a.Flags.Var(excludeTests, exclude.Name, exclude.Usage)
	a.Flags.Var(groupErrors, group.Name, group.Usage)
	return &a
}

type boolFlag struct {
	value bool
	set   func(bool) error
}

func (f *boolFlag) String() string { return strconv.FormatBool(f.value) }

func (*boolFlag) IsBoolFlag() bool { return true }

func (f *boolFlag) Set(s string) error {
	value, err := strconv.ParseBool(s)
	if err != nil {
		return err
	}
	if err := f.set(value); err != nil {
		return err
	}
	f.value = value
	return nil
}
