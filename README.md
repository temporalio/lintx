# lintx

Go analyzers for checks that complement the standard lint suite, for use with [onelint](https://github.com/temporalio/onelint).

There are two kinds of package. An analyzer is one focused check. A rule package is a set of rules taken from a source, such as a style guide or a book, to pick from one rule at a time.

## Analyzers

Each top-level package is one analyzer, named after the package.

- `dircycles`: flags cycles between sibling directory trees in a Go module and shows the package imports behind them.
- `opaqueerrors`: flags errors replaced with a new message when the original came from a call that uses a context and may carry cancellation.
- `parsedbounds`: flags potentially out-of-range constant indexes into results from `strings.Fields`, `strings.Split`, and regexp submatch methods.
- `specificerror`: flags Testify assertions in tests that only check that an error occurred, which pass for any rejection including the wrong one.

## Rule packages


A rule package exports `var Analyzers []*analysis.Analyzer`, one analyzer per rule. `go doc` on the package lists the rules with their summaries, and an analyzer's `Doc` field says what it flags and cites its source. Rules reflect their sources and sometimes disagree with each other, so enable the ones that fit your project.

| Package | Rules | From |
| --- | --- | --- |
| `bourgon` | 4 | Peter Bourgon's writing on industrial Go, such as goroutines that something waits for |
| `cheney` | 23 | Dave Cheney's writing on Go, such as errors handled once |
| `codereview` | 17 | The Go Code Review Comments, such as where interfaces belong |
| `conventions` | 44 | Temporal's conventions for building components, such as which fields a mutex guards |
| `correctness` | 14 | General correctness, such as comparing floating-point numbers with care |
| `edwards` | 9 | Alex Edwards's books on web services, such as server timeouts |
| `googlestyle` | 18 | The Google Go Style Guide and Effective Go, such as how to wrap errors |
| `hygiene` | 11 | General hygiene, such as repeated string literals |
| `johnson` | 2 | Ben Johnson's "Standard Package Layout", about the root domain package |
| `kennedy` | 5 | Bill Kennedy's Ultimate Go and Service, such as layered imports |
| `repoconventions` | 7 | Temporal's conventions for build tags, signatures and time skipping |
| `ryer` | 10 | Mat Ryer's writing on HTTP services, such as a main that only calls run |
| `structure` | 1 | A budget of lines for each function, weighted by how deeply it nests |
| `testconventions` | 14 | Temporal's testing conventions, such as how tests use failpoints |
| `valsorda` | 3 | Filippo Valsorda's security rules, such as comparing secrets in constant time |

## Use with onelint

Pin this module under `sources`, then name a package and the analyzers to turn on under `linters.golangci-lint.checks`. An analyzer package needs no other setup.

```yaml
sources:
  lintx: github.com/temporalio/lintx@<version>

linters:
  golangci-lint:
    checks:
      lintx/googlestyle:
        analyzers:
          errorf_wrap_last: true
          signature_layout: true
      lintx/dircycles:
        analyzers:
          dircycles: true
```

Each analyzer is its own linter, so `//nolint:errorf_wrap_last` silences that rule and no other. An analyzer name must not match another linter's name. `onelint` is the place to read about presets, `exclude` and the `new-only` ratchet.

### Settings

Each setting is a flag of that analyzer, read when the analyzer first runs. Write it under the analyzer's `settings`. A list of plain values becomes one comma-separated flag. A map, or a list that holds maps or lists, is encoded as JSON, so write it as ordinary YAML:

```yaml
      lintx/kennedy:
        analyzers:
          layer_direction:
            settings:
              layers:
                - name: app
                  paths: ["app/**"]
```

### Suppression comments

A rule that reimplements another linter's check honours that linter's suppression comments, such as `//nolint:revive`, `//revive:disable-next-line` or `//lint:ignore SA1029` followed by a reason. The rule drops the finding before golangci-lint sees it. When `nolintlint` is on, a comment that names the other linter and the lintx rule together is reported as unused for the rule. Name only the other linter, or only the lintx rule. Where the other linter reports nothing on that line, name the lintx rule.

golangci-lint handles blanket suppressions such as `//nolint` and `//nolint:all` itself.
