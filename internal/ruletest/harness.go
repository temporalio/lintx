package ruletest

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/scanner"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// Reporter is the part of a *testing.T the harness uses.
type Reporter interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// Environment is a process environment, as os.Environ returns it.
type Environment []string

// Load loads packages from the GOPATH-style tree in the absolute directory
// dir, usually analysistest.TestData(), with their tests, the way analysistest
// does, but once for many analyzers. The environment is the one go list runs
// in, with GOPATH pointed at dir.
func Load(t Reporter, environment Environment, dir string, paths ...string) []*packages.Package {
	t.Helper()
	return load(t, &packages.Config{
		Mode:  packages.LoadAllSyntax,
		Dir:   dir,
		Tests: true,
		Env:   append(slices.Clone(environment), "GOPATH="+dir, "GO111MODULE=off", "GOWORK=off"),
	}, paths...)
}

// LoadModule loads the packages and tests of the module in dir.
func LoadModule(t Reporter, dir string) []*packages.Package {
	t.Helper()
	return load(t, &packages.Config{
		Mode:  packages.LoadAllSyntax | packages.NeedModule,
		Dir:   dir,
		Tests: true,
		Env:   append(os.Environ(), "GO111MODULE=on", "GOWORK=off"),
	}, "./...")
}

func load(t Reporter, config *packages.Config, patterns ...string) []*packages.Package {
	t.Helper()
	pkgs, err := packages.Load(config, patterns...)
	if err != nil {
		t.Fatalf("packages.Load: %v", err)
	}
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			t.Errorf("loading %s: %v", pkg.ID, problem)
		}
	})
	return pkgs
}

// Run runs an analyzer over the loaded packages whose paths, without a _test
// or .test suffix, are listed, and checks its diagnostics against the
// packages' want comments.
func Run(t Reporter, all []*packages.Package, analyzer *analysis.Analyzer, paths ...string) {
	t.Helper()
	var roots []*packages.Package
	for _, pkg := range all {
		base := strings.TrimSuffix(strings.TrimSuffix(pkg.PkgPath, "_test"), ".test")
		if slices.Contains(paths, base) {
			roots = append(roots, pkg)
		}
	}
	if len(roots) == 0 {
		t.Fatalf("no loaded package matches %v", paths)
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, roots, &checker.Options{})
	if err != nil {
		t.Fatalf("checker.Analyze: %v", err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Errorf("%s: %v", action, action.Err)
			continue
		}
		checkAction(t, action)
	}
}

// location is a line of a file.
type location struct {
	file string
	line int
}

// wantText returns the expectation in a comment, after "want", and whether
// the comment is a want comment at all. A want comment may follow other text
// in the same comment after "// want".
func wantText(comment string) (string, bool) {
	text := strings.TrimPrefix(comment, "//")
	if text == comment {
		text = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
	}
	if index := strings.Index(text, "// want"); index >= 0 {
		text = text[index+len("// "):]
	}
	return strings.CutPrefix(strings.TrimSpace(text), "want")
}

// wants collects the expectations in a package's want comments.
func wants(t Reporter, action *checker.Action) map[location][]*regexp.Regexp {
	t.Helper()
	found := map[location][]*regexp.Regexp{}
	for _, file := range action.Package.Syntax {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				rest, ok := wantText(comment.Text)
				if !ok {
					continue
				}
				position := action.Package.Fset.Position(comment.Pos())
				delta, patterns, err := expectations(rest)
				if err != nil {
					t.Errorf("%s: bad want comment: %v", position, err)
					continue
				}
				key := location{file: position.Filename, line: position.Line + delta}
				found[key] = append(found[key], patterns...)
			}
		}
	}
	return found
}

// expectations parses the text of a want comment: an optional +N line
// offset and quoted regular expressions.
func expectations(text string) (int, []*regexp.Regexp, error) {
	var lexer scanner.Scanner
	lexer.Init(strings.NewReader(text))
	lexer.Mode = scanner.ScanStrings | scanner.ScanRawStrings | scanner.ScanInts
	// A malformed literal is reported by the parsing below, not on stderr.
	lexer.Error = func(*scanner.Scanner, string) {}
	delta := 0
	var patterns []*regexp.Regexp
	for token := lexer.Scan(); token != scanner.EOF; token = lexer.Scan() {
		switch token {
		case '+':
			lexer.Scan()
			parsed, err := strconv.Atoi(lexer.TokenText())
			if err != nil {
				return 0, nil, fmt.Errorf("line offset: %w", err)
			}
			delta = parsed
		case scanner.String, scanner.RawString:
			compiled, err := pattern(lexer.TokenText())
			if err != nil {
				return 0, nil, err
			}
			patterns = append(patterns, compiled)
		default:
			return 0, nil, fmt.Errorf("unexpected %s", scanner.TokenString(token))
		}
	}
	return delta, patterns, nil
}

// pattern compiles a quoted regular expression.
func pattern(quoted string) (*regexp.Regexp, error) {
	unquoted, err := strconv.Unquote(quoted)
	if err != nil {
		return nil, fmt.Errorf("pattern: %w", err)
	}
	compiled, err := regexp.Compile(unquoted)
	if err != nil {
		return nil, fmt.Errorf("pattern: %w", err)
	}
	return compiled, nil
}

// checkAction reports each diagnostic no want comment expects and each want
// comment no diagnostic matches.
func checkAction(t Reporter, action *checker.Action) {
	t.Helper()
	expected := wants(t, action)
	for _, diagnostic := range action.Diagnostics {
		position := action.Package.Fset.Position(diagnostic.Pos)
		key := location{file: position.Filename, line: position.Line}
		index := slices.IndexFunc(expected[key], func(pattern *regexp.Regexp) bool { return pattern.MatchString(diagnostic.Message) })
		if index < 0 {
			t.Errorf("%s: unexpected diagnostic: %s", position, diagnostic.Message)
			continue
		}
		expected[key] = slices.Delete(expected[key], index, index+1)
	}
	for key, patterns := range expected {
		for _, pattern := range patterns {
			t.Errorf("%s:%d: no diagnostic matching %q", key.file, key.line, pattern)
		}
	}
}
