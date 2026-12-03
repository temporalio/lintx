// Package googlestyle holds analyzers for rules from the Google Go Style
// Guide, with a few from Effective Go: package and identifier naming,
// constructors, test structure, error wrapping and comparison, package-level
// state, panics, goroutines in constructors, quoting, channel directions,
// durations and exports.
//
// Rules that a type checker cannot decide exactly are heuristics; each
// analyzer's documentation says precisely what it flags.
//
// Its analyzers, each named after its rule, with the summary its
// documentation starts with:
//
//   - generic_package_name: a package is named for what it provides, never with a generic word
//   - no_get_prefix: getters are named X, not GetX
//   - duration_type: durations are time.Duration, never a bare number such as timeoutSecs
//   - constructor_name: a constructor of type T is named NewT, or New for the package's own type
//   - test_table_driven: prefer table-driven tests for many inputs to the same logic
//   - test_compare_cmp: compare structs with cmp.Diff and protos with protocmp, not hand-written field checks
//   - no_assertion_library: no assertion libraries in tests
//   - errorf_wrap_last: put %w at the end: "...: %w"
//   - error_compare_is: compare errors with errors.Is and errors.As, never == or a type assertion
//   - error_typed_nil: do not return a typed nil pointer as an error
//   - init_only_for_setup: use init only for initialization that declarations cannot express
//   - mutable_globals: no mutable package-level variables
//   - must_functions: a Must function panics on failure and is called only at package initialization or in tests
//   - no_library_panic: keep panic out of library code; return errors
//   - no_constructor_goroutine: do not spawn goroutines in constructors or init
//   - format_quote_verb: use %q for strings that need quoting
//   - channel_direction: channel parameters are directional when the function only sends or only receives
//   - unexported_default: unexported is the default; export only what other packages use
package googlestyle
