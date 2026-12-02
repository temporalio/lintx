// Package johnson holds analyzers for the rules of Ben Johnson's "Standard
// Package Layout" about the root domain package: it depends only on the
// standard library, and its declarations expose no types from elsewhere.
//
// The root domain package is the package at the module path, unless the
// root flag of a rule's analyzer names another package path.
package johnson
