# Proposal: rules that look past one package

lintx runs its rules as golangci-lint analyzers. golangci-lint caches a
package's findings by that package's files and its dependencies. A rule
whose verdict depends on other files returns stale findings from a warm
cache. Commit 5852d1d removed such rules from lintx for that reason.

Each kind of rule below gets a mechanism onelint already has:

1. Rules that read other packages or the module's layout run in a
   whole-module command.
2. Rules about CI workflows, scripts and docs run in a file adapter.
3. Proto rules run as a buf plugin.
4. Rules about generated files become a fixer that regenerates and diffs.

`dircycles` belongs in the first group. It has the check, and this command
gives it a runner.

## Module command

Add `cmd/lintx-module`, installed with `go install`. It loads every package
in a Go module, with tests, in one process. It then runs the selected rules
over all of them and prints findings as JSON.

An adapter in `lintx-module/adapter.star` runs it once per module
(`scope: "go-module"`, phase `lint`). Each run starts fresh, and a verdict
reflects the current module.

Each rule stays an `analysis.Analyzer` where it can and passes what it learns
to other packages as analysis facts. A rule that judges the module as a whole,
such as `unused-exported`, runs after the analyzers on what they recorded.

Rules are opt-in, as in the analyzer packages. The adapter takes a `rules`
list. Settings come from the adapter's `config:` mapping, which onelint
writes to a file and passes as `config.file`.

| Needs | Rules |
| --- | --- |
| Other packages' code | `config-in-main`, `discover-interfaces`, `duplicate-code`, `error-path-tested`, `explicit-dependencies`, `export-only-when-imported`, `fewer-larger-packages`, `flags-in-main`, `fuzz-parsers`, `internal-packages`, `main-wires`, `max-bytes-reader`, `no-global-loggers`, `no-package-vars`, `no-pointer-to-builtin`, `no-pointer-to-interface`, `no-pointer-to-reference-type`, `rejection-tested`, `test-parallel`, `unused-exported` |
| The module's directory layout | `component-layout`, `component-root-imports`, `dircycles`, `no-sibling-dependency-imports`, `rapid-property-tests`, `shared-mock-package`, `single-wiring-package`, `test-imports-build-tag` |
| `go.mod` and its tools | `generate-pinned`, `imports-in-gomod`, `justified-dependencies`, `replace-mirrored` |

## Repository files

A `lintx-files` adapter runs `lintx-module files` on the matched files. Users
install one binary and pin one version. These rules read CI workflows,
scripts and docs:

- `ci-race`: CI runs every test with `-race`.
- `no-repeated-test-count`: test scripts and CI use a `-count` of at most 1.
- `mise-run-test-docs`: where mise defines a test task, docs say `mise run test`.
- `trailing-whitespace`: files end without trailing whitespace or blank lines.

`ci-race` and `no-repeated-test-count` judge the workflows as a set. The
adapter passes them in a single run.

`govulncheck-in-ci` asks that CI fail on reachable vulnerabilities. A
`govulncheck` adapter does that directly wherever onelint runs. The rule
becomes that adapter.

## Buf plugin

`proto-no-timestamp`, `proto-time-int64` and `proto-time-presence` move into
`cmd/buf-plugin-lintx`, built with
[bufplugin-go](https://github.com/bufbuild/bufplugin-go). A repository lists
the plugin under `plugins` in `buf.yaml` and names the rules in `lint.use`.
The existing `buf-lint` adapter then reports their findings unchanged.

## Regeneration fixer

`generate-regenerated`, `proto-regenerated` and `generated-not-hand-edited`
compare a change against a base revision. A fixer can check the same thing
from the working tree alone.

A `regenerate` adapter in phase `fix` runs the module's `//go:generate`
directives and `buf generate` in a scratch copy. It prints a unified diff of
the output. `onelint check` reports that diff through `diff(report=True)`, and
`onelint fix` applies it through `diff(apply=True)`.

Stale output and a hand-edited generated file both show up as a diff, and
`onelint fix` repairs both. In a changed-only run, the adapter runs when a
Go file with a `//go:generate` directive, a `.proto` file or a generated file
changed.

## Open questions

- **Version skew.** A source pin fixes the adapter, but users install the
  binaries themselves. onelint could give adapters their source's version.
  The adapter could then run `go run <module>/cmd/lintx-module@<version>` or
  check the installed binary's version. Failing that, the adapter's
  `install` hint names the version, and `lintx-module` reports its own
  version in its output.
- **Speed.** Loading a module with its tests on every check costs more than
  golangci-lint's cached runs. Changed-only runs still load the whole module,
  and onelint keeps the findings in files it owns.
- **`dircycles` configuration.** The lintx README shows it enabled under
  `analyzers`, but the package exports no analyzer. Here it is enabled
  through the `lintx-module` adapter's `rules` list.

## Order

1. `lintx-module` and its adapter, with `dircycles` and the rules that read
   other packages.
2. The layout and `go.mod` rules.
3. `lintx-files` and the `govulncheck` adapter.
4. The buf plugin.
5. The `regenerate` fixer.
