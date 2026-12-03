// Package ryer implements the rules from Mat Ryer's "How I write HTTP
// services in Go after 13 years" and "Idiomatic Go tricks": a main that
// only calls run, injected process globals, signal handling through the
// context, a NewServer that returns http.Handler, routes in one file,
// middleware shaped func(http.Handler) http.Handler, shared JSON helpers,
// self-validating request types, line of sight, and tests that drive the
// program through run.
package ryer
