// Package syntax holds the questions about Go source that many rule packages
// ask, such as which files are hand-written or tests, which function a
// goroutine runs, or whether a call is a log call, and the conventions they
// share for turning a rule into an analyzer.
//
// It imports only the standard library and the rule package, so
// it wraps no dependency and every rule package may import it. Its functions take the parts of an analysis
// pass they need, such as a file set, files and type information, rather
// than the pass itself.
package syntax
