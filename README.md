# lintx

Go analyzers for checks that complement the standard lint suite.

## Analyzers

- `dircycles`: flags cycles between sibling directory trees in a Go module and shows the package imports behind them.
- `googlestyle`: holds rules from the Google Go Style Guide and Effective Go, such as how to wrap errors.
- `kennedy`: holds rules from Bill Kennedy's Ultimate Go and Service, such as layered imports.
- `opaqueerrors`: flags errors replaced with a new message when the original came from a call that uses a context and may carry cancellation.
- `parsedbounds`: flags potentially out-of-range constant indexes into results from `strings.Fields`, `strings.Split`, and regexp submatch methods.
- `repoconventions`: holds Temporal's conventions for build tags, signatures and time skipping.
- `ryer`: holds rules from Mat Ryer's writing on HTTP services, such as a main that only calls run.
- `specificerror`: flags Testify assertions in tests that only check that an error occurred, which pass for any rejection including the wrong one.

## Rule packages

Each package above that holds rules from a source exports `var Analyzers []*analysis.Analyzer`, one analyzer per rule, and `go doc` on the package lists them with their summaries. An analyzer's `Doc` field says exactly what it flags, cites where the rule comes from and names the settings it reads. Each setting is a flag of that analyzer, read when it first runs, and a list is one comma-separated flag.

A structured setting is one flag holding JSON. onelint passes a single value as it is, joins a list with commas and rejects a map, so in `.onelint.yaml` that JSON goes in one quoted string.

To run a package with onelint, add it with `exports: Analyzers`. Adding an entry runs all its analyzers except those listed under `disable`. Set a flag as `<analyzer>.<flag>`. onelint's README shows the configuration.

A rule that reimplements another linter's check honours that linter's suppression comments, such as `//nolint:revive` or `//revive:disable-next-line`. The rule drops the finding before golangci-lint sees it. When `nolintlint` is on, a comment that names the other linter and the lintx entry together is reported as unused for the entry. Name only the other linter, or only the lintx entry. Where the other linter reports nothing on that line, name the lintx entry.
