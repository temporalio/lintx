// Package codereview holds analyzers for rules from the Go Code Review
// Comments, the Go project's list of common review comments: doc comments,
// contexts, copying locks, empty slices, in-band errors, error flow,
// interfaces, named results, pointer parameters, synchronous functions and
// test failure messages.
//
// Analyzers
//
//   - doc_comment_sentence: doc comments are full sentences that begin with the name being documented
//   - context_in_struct: don't store a context.Context in a struct field
//   - custom_context_type: don't use custom context types, or interfaces other than context.Context, in function signatures
//   - context_key_type: context keys are unexported, non-built-in types
//   - copy_lock: don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type
//   - empty_slice_literal: declare empty slices as var s []T, not s := []T{}
//   - in_band_error: no in-band errors: return an extra error or bool instead of -1, "" or nil
//   - indent_error_flow: handle the error first and return; the normal path continues unindented
//   - synchronous_functions: prefer synchronous functions; don't return a channel just to be asynchronous
//   - interface_in_consumer: define interfaces in the package that uses them, not the one that implements them
//   - return_concrete_type: return concrete types, not interfaces
//   - unused_interface: don't define an interface before a second implementation or a consumer needs it
//   - interface_for_mock: don't define an interface just so you can mock it
//   - named_results: named results only where they document something
//   - pointer_to_small_value: don't pass pointers to small values to save bytes
//   - test_failure_message: test failures say what was wrong
//   - got_before_want: in a failure message, got comes before want
package codereview
