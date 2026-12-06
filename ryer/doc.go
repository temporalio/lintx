// Package ryer implements the rules from Mat Ryer's "How I write HTTP
// services in Go after 13 years" and "Code: Align the happy path to the left
// edge": a main that
// only calls run, injected process globals, signal handling through the
// context, a NewServer that returns http.Handler, routes in one file,
// middleware shaped func(http.Handler) http.Handler, shared JSON helpers,
// self-validating request types, line of sight, and tests that drive the
// program through run.
//
// Its analyzers, each named after its rule, with the summary its
// documentation starts with:
//
//   - main_calls_run: main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error
//   - no_os_globals: outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values
//   - signal_notify_context: handle termination with signal.NotifyContext in run
//   - new_server: NewServer takes every dependency as an argument and returns an http.Handler
//   - routes_file: all routes are registered in one routes.go file
//   - middleware_shape: middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it
//   - json_helpers: JSON is encoded and decoded through shared generic helpers, not inline in each handler
//   - valid_method: a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one
//   - line_of_sight: line of sight: the happy path stays at the left margin
//   - test_through_run: tests drive the program through run() end to end
package ryer
