# lintx

Go analyzers for checks that complement the standard lint suite, for use with [onelint](https://github.com/temporalio/onelint).

Each top-level directory is a Go package. There are two kinds. An analyzer package is one focused check, named after the package. A rule package is a set of rules taken from a source, such as a style guide or a book, to pick from one rule at a time.

A rule package exports `var Analyzers []*analysis.Analyzer`, one analyzer per rule. Run `go doc github.com/temporalio/lintx/<package>` to list a package's rules with their summaries; an analyzer's `Doc` field says what it flags and cites its source. Rules reflect their sources and sometimes disagree with each other, so enable the ones that fit your project.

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
      lintx/repoconventions:
        analyzers:
          signature_layout: true
      lintx/temporal-testx:
        analyzers:
          specificerror: true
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
