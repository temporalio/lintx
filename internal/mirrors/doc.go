// Package mirrors honours the suppression comments of other linters for the
// rules that reimplement their checks, as golangci-lint and revive do.
//
// golangci-lint matches //nolint by linter name, so a comment written for
// revive or staticcheck does not reach an analyzer of this module. A rule
// whose RuleInfo lists the checks it mirrors gets its analyzer wrapped by
// [Honour]: a finding is dropped when the file's //nolint, //lint:ignore,
// //lint:file-ignore or //revive:disable comments cover its line and
// silence a check the rule mirrors.
package mirrors
