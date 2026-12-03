# lintx

Go analyzers for checks that complement the standard lint suite.

## Analyzers

- `bourgon`: holds rules from Peter Bourgon's writing on industrial Go, such as goroutines that something waits for.
- `cheney`: holds rules from Dave Cheney's writing on Go, such as errors handled once.
- `codereview`: holds rules from the Go Code Review Comments, such as where interfaces belong.
- `conventions`: holds Temporal's conventions for building components, such as which fields a mutex guards.
- `correctness`: holds general correctness rules, such as comparing floating-point numbers with care.
- `dircycles`: flags cycles between sibling directory trees in a Go module and shows the package imports behind them.
- `edwards`: holds rules from Alex Edwards's books on web services, such as server timeouts.
- `googlestyle`: holds rules from the Google Go Style Guide and Effective Go, such as how to wrap errors.
- `hygiene`: holds general hygiene rules, such as repeated string literals.
- `johnson`: holds rules from Ben Johnson's "Standard Package Layout" about the root domain package.
- `kennedy`: holds rules from Bill Kennedy's Ultimate Go and Service, such as layered imports.
- `opaqueerrors`: flags errors replaced with a new message when the original came from a call that uses a context and may carry cancellation.
- `parsedbounds`: flags potentially out-of-range constant indexes into results from `strings.Fields`, `strings.Split`, and regexp submatch methods.
- `repoconventions`: holds Temporal's conventions for build tags, signatures and time skipping.
- `ryer`: holds rules from Mat Ryer's writing on HTTP services, such as a main that only calls run.
- `specificerror`: flags Testify assertions in tests that only check that an error occurred, which pass for any rejection including the wrong one.
- `structure`: holds each function to a budget of lines weighted by how deeply they nest.
- `testconventions`: holds Temporal's testing conventions, such as how tests use failpoints.
- `valsorda`: holds Filippo Valsorda's security rules, such as comparing secrets in constant time.

## Rule packages

Each package above that holds rules from a source exports `var Analyzers []*analysis.Analyzer`, one analyzer per rule. `go doc` lists them, and each analyzer's documentation says what it flags and cites its source. An analyzer reads its settings from its flags when it first runs. A list is one comma-separated flag, and a structured setting is one flag holding JSON.

To run a package with onelint, add it with `exports: Analyzers`. Leave out analyzers you don't want with `disable`, and set a flag as `<analyzer>.<flag>`. onelint's README shows the configuration.

In `.onelint.yaml`, write a JSON flag's value as one quoted string, such as `layer_direction.layers: '[{"name":"app","paths":["app/**"]}]'`. A YAML list or map reaches the flag as Go's text for it, which is not JSON.

A rule that reimplements another linter's check honours that linter's suppression comments, such as `//nolint:revive`, `//lint:ignore` or `//revive:disable`. The rule drops the finding before golangci-lint sees it. When `nolintlint` is on, a comment that names the other linter and the lintx entry together is reported as unused for the entry. Name only the other linter, or only the lintx entry. Where the other linter reports nothing on that line, name the lintx entry.
