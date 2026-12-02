// Package setting reads a rule's settings from the flags of its analyzer.
//
// Each exported field of a rule's settings struct becomes one flag of the
// analyzer, named after the field's json tag. Text, numbers and booleans are
// plain flags. A list of strings is a comma-separated flag, whose elements
// lose the spaces around them; an empty element is dropped. Any other value,
// such as a list of structs or a map, is one flag holding JSON, which a YAML
// configuration writes as a quoted string. A field's example tag shows such
// a value in error messages; its default does otherwise. A flag that is not
// set keeps the field's default.
//
// Flags are read when the analyzer first runs, not when it is built, so a
// driver may set them after building it. A value that does not parse, or
// that the rule rejects, fails the analyzer with an error that names the
// flag as <analyzer>.<flag>; with several such flags, it names each, in
// order.
package setting

import (
	"bytes"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// listSeparator separates the elements of a list flag.
const listSeparator = ","

// kind is how a flag's text becomes a field's value.
type kind int

const (
	kindText kind = iota
	kindInt
	kindFloat
	kindBool
	kindList
	kindUnmarshalText
	kindJSON
)

// Error is a flag whose value is not valid.
type Error struct {
	// Flag names the flag as <analyzer>.<flag>.
	Flag string
	// Err says what is wrong with the value.
	Err error
}

func (e *Error) Error() string {
	return "flag " + e.Flag + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// Invalid returns an error a rule's prepare function returns to reject the
// value of the flag named name, which is the json name of a field.
func Invalid(name string, err error) error {
	return &fieldError{name: name, err: err}
}

// fieldError is an error of prepare about one field, which Get turns into
// an [Error] naming the analyzer's flag.
type fieldError struct {
	name string
	err  error
}

func (e *fieldError) Error() string { return e.name + ": " + e.err.Error() }

// field is the flag of one field of a settings struct. It implements
// flag.Value and records the text it is set to.
type field struct {
	owner interface{ reset() }
	index int
	kind  kind
	text  string
	set   bool
	// example is a value a JSON flag may take, for its error messages.
	example string
}

// String returns the flag's text: the value it was set to, or the default.
func (f *field) String() string {
	if f == nil {
		return ""
	}
	return f.text
}

// Set records the flag's text, which is parsed when the analyzer runs.
func (f *field) Set(text string) error {
	f.text, f.set = text, true
	f.owner.reset()
	return nil
}

// IsBoolFlag reports whether the flag is a boolean, which the flag package
// lets a command line set by its name alone.
func (f *field) IsBoolFlag() bool { return f.kind == kindBool }

// IsJSON reports whether the flag holds JSON. internal/ruletest uses it to
// pass a rule's structured settings to the flag as they are.
func (f *field) IsJSON() bool { return f.kind == kindJSON }

// Settings are the settings of one analyzer, of type T, which its flags set,
// prepared for its checks as a P.
type Settings[T, P any] struct {
	analyzer string
	defaults T
	fields   map[string]*field
	prepare  func(T) (P, error)

	mu       sync.Mutex
	done     bool
	prepared P
	err      error
}

// Bind registers a flag on a for each exported field of defaults, a struct
// holding the rule's default settings, and returns the settings those flags
// set. Prepare validates the settings and turns them into what the checks
// use; it runs once, when the analyzer first asks for them.
func Bind[T, P any](a *analysis.Analyzer, defaults T, prepare func(T) (P, error)) *Settings[T, P] {
	return BindOnly(a, defaults, prepare)
}

// BindOnly is [Bind] for a rule that reads only some of the fields of its
// settings struct: only the fields with the json names given get flags,
// and the others keep their defaults. With no names, every field gets one.
func BindOnly[T, P any](a *analysis.Analyzer, defaults T, prepare func(T) (P, error), names ...string) *Settings[T, P] {
	s := &Settings[T, P]{analyzer: a.Name, defaults: defaults, fields: map[string]*field{}, prepare: prepare}
	value := reflect.ValueOf(defaults)
	if value.Kind() != reflect.Struct {
		panic(fmt.Sprintf("setting: settings of %s are a %s, not a struct", a.Name, value.Kind()))
	}
	for index := range value.NumField() {
		structField := value.Type().Field(index)
		name, _, _ := strings.Cut(structField.Tag.Get("json"), ",")
		if !structField.IsExported() || name == "" || name == "-" || len(names) > 0 && !slices.Contains(names, name) {
			continue
		}
		f := &field{owner: s, index: index, kind: kindOf(structField.Type)}
		text, err := format(f.kind, value.Field(index))
		if err != nil {
			panic(fmt.Sprintf("setting: default of %s.%s: %v", a.Name, name, err))
		}
		f.text, f.example = text, text
		if example := structField.Tag.Get("example"); example != "" {
			f.example = example
		}
		s.fields[name] = f
		a.Flags.Var(f, name, usage(f.kind, structField.Tag.Get("doc")))
	}
	for _, name := range names {
		if s.fields[name] == nil {
			panic(fmt.Sprintf("setting: settings of %s have no field %q", a.Name, name))
		}
	}
	return s
}

// Plain is [Bind] for settings the checks use as they are, after check
// accepts them. Check may be nil.
func Plain[T any](a *analysis.Analyzer, defaults T, check func(T) error) *Settings[T, T] {
	return Bind(a, defaults, func(value T) (T, error) {
		if check != nil {
			if err := check(value); err != nil {
				return value, err
			}
		}
		return value, nil
	})
}

// reset forgets the prepared settings once a flag changes.
func (s *Settings[T, P]) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done = false
}

// Get returns the prepared settings, parsing the flags the first time.
func (s *Settings[T, P]) Get() (P, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.done {
		s.prepared, s.err = s.load()
		s.done = true
	}
	return s.prepared, s.err
}

// load parses the flags that were set over the defaults and prepares them.
func (s *Settings[T, P]) load() (P, error) {
	var zero P
	value := reflect.New(reflect.TypeOf(s.defaults)).Elem()
	value.Set(reflect.ValueOf(s.defaults))
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(s.fields)) {
		f := s.fields[name]
		if !f.set {
			continue
		}
		if err := parse(f.kind, f.text, value.Field(f.index)); err != nil {
			flagName := s.analyzer + "." + name
			if f.kind == kindJSON {
				err = fmt.Errorf("%w; the value must be a string holding JSON, such as %s: '%s'", err, flagName, f.example)
			}
			errs = append(errs, &Error{Flag: flagName, Err: err})
		}
	}
	if len(errs) > 0 {
		return zero, errors.Join(errs...)
	}
	prepared, err := s.prepare(value.Interface().(T))
	if err != nil {
		if fieldErr, ok := errors.AsType[*fieldError](err); ok {
			return zero, &Error{Flag: s.analyzer + "." + fieldErr.name, Err: fieldErr.err}
		}
		return zero, fmt.Errorf("settings of %s: %w", s.analyzer, err)
	}
	return prepared, nil
}

// Run returns an analyzer's run function: it gets the settings and calls
// check with them, or fails when they are not valid.
func Run[T, P any](s *Settings[T, P], check func(*analysis.Pass, P)) func(*analysis.Pass) (any, error) {
	return func(pass *analysis.Pass) (any, error) {
		prepared, err := s.Get()
		if err != nil {
			return nil, err
		}
		check(pass, prepared)
		return nil, nil
	}
}

var textUnmarshaler = reflect.TypeFor[encoding.TextUnmarshaler]()

// kindOf returns how a flag sets a field of type t.
func kindOf(t reflect.Type) kind {
	switch {
	case reflect.PointerTo(t).Implements(textUnmarshaler):
		return kindUnmarshalText
	case t.Kind() == reflect.String:
		return kindText
	case t.Kind() == reflect.Bool:
		return kindBool
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Int64:
		return kindInt
	case t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64:
		return kindFloat
	case t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.String && !reflect.PointerTo(t.Elem()).Implements(textUnmarshaler):
		return kindList
	}
	return kindJSON
}

// usage describes a flag of kind k, after the field's doc tag.
func usage(k kind, doc string) string {
	var form string
	switch k {
	case kindList:
		form = "comma-separated list"
	case kindJSON:
		form = "JSON"
	case kindInt:
		form = "integer"
	case kindFloat:
		form = "number"
	case kindBool:
		form = "boolean"
	default:
		form = "text"
	}
	if doc == "" {
		return form
	}
	return doc + " (" + form + ")"
}

// format returns the text of a flag of kind k that sets value.
func format(k kind, value reflect.Value) (string, error) {
	switch k {
	case kindText:
		return value.String(), nil
	case kindBool:
		return strconv.FormatBool(value.Bool()), nil
	case kindInt:
		return strconv.FormatInt(value.Int(), 10), nil
	case kindFloat:
		return strconv.FormatFloat(value.Float(), 'g', -1, 64), nil
	case kindList:
		parts := make([]string, value.Len())
		for i := range parts {
			parts[i] = value.Index(i).String()
			if strings.Contains(parts[i], listSeparator) {
				return "", fmt.Errorf("list element %q holds a comma", parts[i])
			}
		}
		return strings.Join(parts, listSeparator), nil
	case kindUnmarshalText:
		text, err := value.Interface().(encoding.TextMarshaler).MarshalText()
		return string(text), err
	}
	text, err := json.Marshal(value.Interface())
	return string(text), err
}

// parse sets value from the text of a flag of kind k.
func parse(k kind, text string, value reflect.Value) error {
	switch k {
	case kindText:
		value.SetString(text)
	case kindBool:
		b, err := strconv.ParseBool(text)
		if err != nil {
			return fmt.Errorf("%q is not a boolean", text)
		}
		value.SetBool(b)
	case kindInt:
		n, err := strconv.ParseInt(text, 10, value.Type().Bits())
		if err != nil {
			return fmt.Errorf("%q is not an integer", text)
		}
		value.SetInt(n)
	case kindFloat:
		n, err := strconv.ParseFloat(text, value.Type().Bits())
		if err != nil {
			return fmt.Errorf("%q is not a number", text)
		}
		value.SetFloat(n)
	case kindList:
		list := reflect.MakeSlice(value.Type(), 0, 0)
		if text != "" {
			for _, part := range strings.Split(text, listSeparator) {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				element := reflect.New(value.Type().Elem()).Elem()
				element.SetString(part)
				list = reflect.Append(list, element)
			}
		}
		value.Set(list)
	case kindUnmarshalText:
		fresh := reflect.New(value.Type())
		if err := fresh.Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(text)); err != nil {
			return err
		}
		value.Set(fresh.Elem())
	default:
		fresh := reflect.New(value.Type())
		decoder := json.NewDecoder(bytes.NewReader([]byte(text)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(fresh.Interface()); err != nil {
			return fmt.Errorf("not valid JSON: %w", err)
		}
		if decoder.More() {
			return errors.New("not valid JSON: text after the value")
		}
		value.Set(fresh.Elem())
	}
	return nil
}
