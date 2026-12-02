// Package repoconventions checks conventions of Temporal's Go code that
// span a package's directory or its call sites: which files carry the
// integration build tag, how split signatures are laid out, that packages
// with logic have property tests, and how logical and physical timestamps
// are kept apart when time is skipped.
//
// The rules about a directory read it from disk, so they also see the files
// the build excludes.
package repoconventions
