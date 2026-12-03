// Package repoconventions checks conventions of Temporal's Go code about
// build tags, signatures and time skipping: which files carry the
// integration build tag, how split signatures are laid out, and how logical
// and physical timestamps are kept apart when time is skipped.
//
// The build-tag rules also check the package's files that the build
// excludes, which they read from disk.
package repoconventions
