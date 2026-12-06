// Package temporaltestx holds Temporal's testx rules for tests.
//
// The specificerror analyzer reports tests that assert only that a rejection happened.
// A test whose only checks on an error are Error, NotNil or NotEmpty passes for
// any rejection, including the wrong one. The analyzer treats other uses of the
// same value as evidence that the test checks it, except for presence and size checks
// such as NoError, Nil, Empty and Len.
//
// Analyzers
//
//   - specificerror: tests check which error occurred when they expect a rejection
package temporaltestx
