// Package syntax holds the questions about Go source that many rule packages
// ask, such as which files are hand-written or tests, or which function a
// goroutine runs, and the conventions they share for turning a rule into an
// analyzer.
//
// Its functions take the parts of an analysis pass they need, such as a file
// set, files and type information, rather than the pass itself.
package syntax
