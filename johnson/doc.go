// Package johnson holds analyzers for the rules of Ben Johnson's "Standard
// Package Layout": a root domain package that depends only on the standard
// library, subpackages that each wrap one dependency, a single package that
// wires them together, and mocks kept in one shared package.
//
// The root domain package is the package at the module path, unless the
// root flag of a rule's analyzer names another package path. A dependency
// subpackage is a package inside the root's tree, other than the root, whose
// non-test files import a package that is neither in the standard library
// nor in the root's tree.
package johnson
