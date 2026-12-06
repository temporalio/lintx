// Package structure holds every function to a budget of lines weighted by
// how deeply each is nested. The check follows moshez/stolid, a Python
// linter.
//
// Analyzers
//
//   - nesting_weighted_length: every function fits a weighted-line budget in which nested lines cost more
package structure
