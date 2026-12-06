// Package testconventions checks the testing conventions of Temporal's Go
// code: which assertion and logging helpers tests use, how failpoints and
// mock clocks are used, which files need the test_dep build tag, which
// behaviours need negative tests, and that every package explains itself in
// a doc.go file.
//
// Analyzers
//
//   - testify_assertions_only: assertions use testify/require and testify/assert only
//   - require_in_setup: use require for preconditions and setup checks
//   - advance_mock_clock: advance an available quartz.Mock clock instead of using Eventually
//   - clock_injected: production code takes time from an injected clock, such as a quartz.Clock
//   - test_logger: tests use the test logger, never a no-op or standard logger
//   - error_log_opt_out_comment: a test logger option that tolerates error logs needs a comment naming the expected log
//   - failpoints_over_interfaces: inject faults with failpoints, not ad-hoc test-only interfaces
//   - failpoint_key_enum: failpoint keys are constants of the failpoint key enum
//   - failpoint_handle_released: every blocking failpoint's handle is waited on and disabled
//   - failpoint_wait_context: a failpoint's Wait gets t.Context()
//   - test_helper_build_tag: a test helper file that isn't _test.go has //go:build test_dep
//   - duplicated_test_helpers: test helpers duplicated across a package's test files become a method on the relevant type
//   - test_max_wait: every unit test finishes within a bound, 3 minutes by default
//   - doc_go: every package has a doc.go explaining its concepts and terminology
package testconventions
