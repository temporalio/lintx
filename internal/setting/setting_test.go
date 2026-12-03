package setting_test

import (
	"errors"
	"flag"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/setting"
)

// duration is a setting written as text, such as "3m".
type duration time.Duration

func (d duration) MarshalText() ([]byte, error) { return []byte(time.Duration(d).String()), nil }

func (d *duration) UnmarshalText(text []byte) error {
	parsed, err := time.ParseDuration(string(text))
	*d = duration(parsed)
	return err
}

type layer struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
}

type glob string

type settings struct {
	Name     string            `json:"name"`
	Max      int               `json:"max"`
	Budget   float64           `json:"budget"`
	Strict   bool              `json:"strict"`
	Names    []string          `json:"names"`
	Globs    []glob            `json:"globs"`
	Wait     duration          `json:"wait"`
	Layers   []layer           `json:"layers"`
	Reasons  map[string]string `json:"reasons"`
	internal string
	Skipped  string `json:"-"`
}

func defaults() settings {
	return settings{
		Name: "run", Max: 5, Budget: 1.5, Names: []string{"a", "b"}, Wait: duration(time.Minute),
		Layers: []layer{{Name: "app", Paths: []string{"app/**"}}},
	}
}

func newAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{Name: "rule", Doc: "rule"}
}

func TestDefaults(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.Plain(a, defaults(), nil)
	got, err := s.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if diff := cmp.Diff(defaults(), got, cmp.AllowUnexported(settings{})); diff != "" {
		t.Errorf("Get() mismatch (-want +got):\n%s", diff)
	}
	texts := map[string]string{}
	a.Flags.VisitAll(func(f *flag.Flag) { texts[f.Name] = f.DefValue })
	want := map[string]string{
		"name": "run", "max": "5", "budget": "1.5", "strict": "false", "names": "a,b", "globs": "",
		"wait": "1m0s", "layers": `[{"name":"app","paths":["app/**"]}]`, "reasons": "null",
	}
	if diff := cmp.Diff(want, texts); diff != "" {
		t.Errorf("flag defaults mismatch (-want +got):\n%s", diff)
	}
}

func TestSetFlags(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.Plain(a, defaults(), nil)
	for name, value := range map[string]string{
		"name": "main", "max": "7", "budget": "2", "strict": "true", "names": "", "globs": " x/** , y,",
		"wait": "3m", "layers": `[{"name": "core", "paths": ["core"]}]`, "reasons": `{"m": "why"}`,
	} {
		if err := a.Flags.Set(name, value); err != nil {
			t.Fatalf("Set(%s) error = %v", name, err)
		}
	}
	got, err := s.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	want := settings{
		Name: "main", Max: 7, Budget: 2, Strict: true, Names: []string{}, Globs: []glob{"x/**", "y"},
		Wait: duration(3 * time.Minute), Layers: []layer{{Name: "core", Paths: []string{"core"}}}, Reasons: map[string]string{"m": "why"},
	}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(settings{})); diff != "" {
		t.Errorf("Get() mismatch (-want +got):\n%s", diff)
	}
	if err := a.Flags.Set("max", "8"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(); got.Max != 8 {
		t.Errorf("after setting max again, Max = %d, want 8", got.Max)
	}
}

func TestInvalidFlags(t *testing.T) {
	t.Parallel()
	for name, value := range map[string]string{
		"max": "five", "budget": "x", "strict": "maybe", "wait": "soon", "layers": `[{"name": "a", "other": 1}]`, "reasons": `{} {}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newAnalyzer()
			s := setting.Plain(a, defaults(), nil)
			if err := a.Flags.Set(name, value); err != nil {
				t.Fatal(err)
			}
			_, err := s.Get()
			if (name == "layers" || name == "reasons") && !strings.Contains(err.Error(), "the value must be a string holding JSON, such as rule."+name+": '") {
				t.Errorf("Get() error = %v, want it to show a JSON value", err)
			}
			var flagErr *setting.Error
			if !errors.As(err, &flagErr) || flagErr.Flag != "rule."+name || !strings.HasPrefix(err.Error(), "flag rule."+name+": ") {
				t.Errorf("Get() error = %v, want an error naming flag rule.%s", err, name)
			}
		})
	}
}

func TestPrepare(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.Bind(a, struct {
		Pattern string `json:"pattern"`
	}{Pattern: "^a"}, func(v struct {
		Pattern string `json:"pattern"`
	}) (*regexp.Regexp, error) {
		compiled, err := regexp.Compile(v.Pattern)
		if err != nil {
			return nil, setting.Invalid("pattern", err)
		}
		return compiled, nil
	})
	got, err := s.Get()
	if err != nil || got.String() != "^a" {
		t.Errorf("Get() = %v, %v, want ^a", got, err)
	}
	if err := a.Flags.Set("pattern", "a,("); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(); err == nil || !strings.HasPrefix(err.Error(), "flag rule.pattern: ") {
		t.Errorf("Get() error = %v, want an error naming flag rule.pattern", err)
	}
	other := setting.Plain(newAnalyzer(), struct{}{}, func(struct{}) error { return errors.New("never valid") })
	if _, err := other.Get(); err == nil || err.Error() != "settings of rule: never valid" {
		t.Errorf("Get() error = %v, want the analyzer's settings error", err)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.Plain(a, defaults(), nil)
	var seen int
	run := setting.Run(s, func(_ *analysis.Pass, v settings) { seen = v.Max })
	if _, err := run(nil); err != nil || seen != 5 {
		t.Errorf("run() = %v, saw Max %d, want no error and 5", err, seen)
	}
	if err := a.Flags.Set("max", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(nil); err == nil {
		t.Errorf("run() with an invalid flag: no error")
	}
}

func TestUsage(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	setting.Plain(a, struct {
		Names []string `json:"names" doc:"names to flag"`
		Max   int      `json:"max"`
	}{}, nil)
	if got := a.Flags.Lookup("names").Usage; got != "names to flag (comma-separated list)" {
		t.Errorf("usage of names = %q", got)
	}
	if got := a.Flags.Lookup("max").Usage; got != "integer" {
		t.Errorf("usage of max = %q", got)
	}
}

func TestBadDefaults(t *testing.T) {
	t.Parallel()
	for name, defaults := range map[string]any{
		"not a struct": 1,
		"comma in list": struct {
			Names []string `json:"names"`
		}{Names: []string{"a,b"}},
		"unmarshallable": struct {
			F func() `json:"f"`
		}{},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if recover() == nil {
					t.Errorf("Plain() with defaults %v did not panic", defaults)
				}
			}()
			setting.Plain(newAnalyzer(), defaults, nil)
		})
	}
}

func TestJSONExample(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.Plain(a, struct {
		Layers []layer `json:"layers" example:"[{\"name\":\"app\"}]"`
	}{}, nil)
	// onelint writes a YAML list of maps with fmt.Sprint.
	if err := a.Flags.Set("layers", "[map[name:app]]"); err != nil {
		t.Fatal(err)
	}
	_, err := s.Get()
	want := `flag rule.layers: not valid JSON: invalid character 'm' looking for beginning of value; the value must be a string holding JSON, such as rule.layers: '[{"name":"app"}]'`
	if err == nil || err.Error() != want {
		t.Errorf("Get() error = %v, want %s", err, want)
	}
}

func TestBoolFlag(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	setting.Plain(a, defaults(), nil)
	isBool := func(name string) bool {
		b, ok := a.Flags.Lookup(name).Value.(interface{ IsBoolFlag() bool })
		return ok && b.IsBoolFlag()
	}
	if !isBool("strict") || isBool("max") {
		t.Errorf("IsBoolFlag: strict %v, max %v; want true, false", isBool("strict"), isBool("max"))
	}
	if err := a.Flags.Parse([]string{"-strict"}); err != nil {
		t.Errorf("parsing -strict alone: %v", err)
	}
}

func TestSeveralBadFlags(t *testing.T) {
	t.Parallel()
	for range 20 {
		a := newAnalyzer()
		s := setting.Plain(a, defaults(), nil)
		for _, name := range []string{"max", "budget", "strict"} {
			if err := a.Flags.Set(name, "x"); err != nil {
				t.Fatal(err)
			}
		}
		_, err := s.Get()
		want := "flag rule.budget: \"x\" is not a number\nflag rule.max: \"x\" is not an integer\nflag rule.strict: \"x\" is not a boolean"
		if err == nil || err.Error() != want {
			t.Fatalf("Get() error = %v, want %s", err, want)
		}
	}
}

func TestBindOnly(t *testing.T) {
	t.Parallel()
	a := newAnalyzer()
	s := setting.BindOnly(a, defaults(), func(v settings) (settings, error) { return v, nil }, "max", "names")
	var names []string
	a.Flags.VisitAll(func(f *flag.Flag) { names = append(names, f.Name) })
	if diff := cmp.Diff([]string{"max", "names"}, names); diff != "" {
		t.Errorf("flags mismatch (-want +got):\n%s", diff)
	}
	if err := a.Flags.Set("max", "9"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get()
	if err != nil || got.Max != 9 || got.Name != "run" {
		t.Errorf("Get() = %+v, %v; want max 9 and the default name", got, err)
	}
	defer func() {
		if recover() == nil {
			t.Errorf("BindOnly with an unknown field did not panic")
		}
	}()
	setting.BindOnly(newAnalyzer(), defaults(), func(v settings) (settings, error) { return v, nil }, "absent")
}
