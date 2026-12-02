// Package googlestyle holds analyzers for rules from the Google Go Style
// Guide, with a few from Effective Go: package and identifier naming,
// constructors, test structure, error wrapping and comparison, package-level
// state, panics, goroutines in constructors, quoting, channel directions,
// durations and exports.
//
// Rules that a type checker cannot decide exactly are heuristics; each
// analyzer's documentation says precisely what it flags.
package googlestyle
