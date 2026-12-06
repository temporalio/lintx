# ❖ lintx

lintx provides Go analyzers that complement the standard lint suite. It also
provides tool adapters for [onelint](https://github.com/temporalio/onelint).

## Using lintx

### Install and pin

Install onelint and run `onelint init` in your repository. Keep the `version`
it writes to `.onelint.yaml`. Add lintx as a source and replace `<version>` in
the example with the lintx release you want.

```sh
go install github.com/temporalio/onelint@latest
onelint init
```

### Presets

Pick one preset in `extends`. `standard` includes `go`, and `strict`
includes both `standard` and `go`.

```yaml
sources:
  lintx: github.com/temporalio/lintx@<version>
extends: [lintx/presets/standard]
```

- `lintx/go` enables selected golangci-lint checks, errortype, and checks from
  `googlestyle`, `repoconventions`, and `workflowcheck`, plus the `gci`
  and `gofumpt` formatters.
- `lintx/standard` adds tool adapters for applicable files and time-skipping
  checks for Temporal code.
- `lintx/strict` is reserved for the strictest set. It adds nothing to
  `standard` yet.
- `lintx/nilaway` runs the upstream NilAway analyzer with its default settings.
  To opt in, add `lintx/presets/nilaway` to `extends`. On an existing codebase,
  use onelint's `new-only` setting to report new findings.

Run `onelint config` to see the resolved configuration and the names of the
presets that set each value. Run `onelint check` to lint your repository.

### Enable analyzers

Run `go doc github.com/temporalio/lintx/googlestyle` to list that package's
rules and summaries. Substitute the package you want to inspect. Rules
reflect their sources and can disagree. Enable the ones that fit your project.

Use `alias/package` under `linters.golangci-lint.checks`. Set each analyzer
you want to run to `true` under `analyzers`. This example uses the `lintx`
source declared above.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/dircycles:
        analyzers:
          dircycles: true
      lintx/googlestyle:
        analyzers:
          errorf_wrap_last: true
      lintx/repoconventions:
        analyzers:
          signature_layout: true
      lintx/temporal-testx:
        analyzers:
          specificerror: true
```

### Settings

Put an analyzer's settings under its `settings` key. The keys are analyzer
flags. Rules using lintx's settings helper read their flags when they first
run. A list of scalars becomes a comma-separated flag value. Maps and lists
containing maps or lists are encoded as JSON. If a flag needs a JSON array
of scalars, use a quoted JSON string.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/kennedy:
        analyzers:
          layer_direction:
            settings:
              layers:
                - name: app
                  paths: ["app/**"]
      lintx/workflowcheck:
        analyzers:
          workflowcheck:
            settings:
              decls:
                time.Now: false
```

See the onelint documentation for preset overrides, `exclude`, and the
`new-only` ratchet. [onelint configuration](https://github.com/temporalio/onelint#configuration)

### Suppression comments

onelint registers each enabled analyzer as a separate golangci-lint linter
using its name. Use `//nolint:errorf_wrap_last` to silence that rule.
golangci-lint handles blanket suppressions such as `//nolint` and
`//nolint:all`.

A rule that mirrors another linter's check also honors that check's
suppression comments. For example, a mirrored finding may be suppressed by
`//nolint:revive`, `//revive:disable-next-line`, or `//lint:ignore SA1029`
followed by a reason where the directive requires one. The analyzer drops
the finding before golangci-lint sees it. Name one linter in the directive
for that finding. If you name both, `nolintlint` can flag the lintx name as
unused. If the other linter reports nothing on that line, name the lintx rule.

### Tool adapters

Enable adapters directly under `formatters` or `linters`. Install the tools
they run on `PATH`. lintx provides the `buf-format` and `shfmt` formatters
and the `actionlint`, `buf-lint`, `hadolint`, and `shellcheck` linters.

```yaml
formatters:
  lintx/shfmt: true

linters:
  lintx/shellcheck: true
```

### Upgrade lintx

Read the release notes and apply any listed configuration changes. Update the
lintx pin in `.onelint.yaml`, then run `onelint config` and `onelint check`.
[lintx releases](https://github.com/temporalio/lintx/releases)

## Writing for lintx

### Package layout

Put analyzer code in a top-level Go package. An analyzer package implements
one focused check named after the package. A rule package groups checks from
a source such as a style guide or book. Users enable each rule separately.
Preset YAML lives in `presets/`. Each tool adapter has its own directory.

### Add an analyzer

For a focused check, export `var Analyzer *analysis.Analyzer` or
`var Analyzers []*analysis.Analyzer` with one entry. For a rule package,
export `var Analyzers []*analysis.Analyzer` with one entry per rule.

Add each rule's name and summary to the package comment in `doc.go` so
`go doc` lists the rules. Use the analyzer's `Doc` field to explain what
it flags and cite the rule's source. Rule IDs use hyphens where the analyzer
names use underscores. Choose a lowercase analyzer name that differs from
other analyzer, linter, and formatter names. Avoid names that start with
`all`.

Use `internal/rule` for rule metadata and name conversion and
`internal/syntax` for shared Go analysis helpers. Use `internal/setting`
for analyzer flag values and `internal/mirrors` for suppression comments
from checks a rule mirrors.

### Add tests

Put analyzer tests in the package they exercise and fixture code under its
`testdata/` directory. Use `internal/ruletest` to run rules against fixtures
with `// want` comments and check rule documentation and suppressions.

Put test cases in methods on a suite from `go.temporal.io/testx/parallelsuite`.
Call `parallelsuite.Run` from each top-level `Test` function.

Register new analyzer packages in `internal/analyzerregistry/registry.go`.
The root `analyzers_test.go` discovers packages that export analyzers and
checks that they are registered. It also checks that analyzer names are unique
and that the registered analyzer count matches a fixed total. Update that
total deliberately when you add or remove a rule.

### Edit adapters and presets

Put a tool's Starlark definition in `<tool>/adapter.star` at the module root.
Set its phase, declare its options, and define how it runs and reports
findings. [onelint adapter tutorial](https://github.com/temporalio/onelint/blob/main/docs/adapters.md)

Edit `presets/*.yaml` to change the shared configuration. Keep source,
formatter, check, and analyzer keys sorted. Run `go test ./presets` to
validate preset definitions and enabled analyzer names.

### Release

Use a `v1.N.0` tag for a minor release. Run the Release workflow from the
default branch with the version you want to publish. It verifies the module,
runs `make test` and `go vet ./...`, and then creates the tag and GitHub
release.

Document migrations in the release notes when users need to change their
configuration, such as after an analyzer rename or a preset change.
