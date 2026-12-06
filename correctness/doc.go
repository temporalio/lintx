// Package correctness holds analyzers for general Go correctness rules: bug
// patterns around loops, errors, floating-point comparison, closing
// resources, protocol buffers and structured logging.
//
// Analyzers
//
//   - defer_in_loop: no defer inside a loop body.
//   - atomic_functions: use atomic types instead of sync/atomic functions on raw fields.
//   - empty_select: no select {} or busy loops with an empty default in production code.
//   - spin_loop: no for loop that spins without blocking.
//   - strconv_error: check strconv parse errors.
//   - unchecked_close: check Close, Flush and Sync errors on writable resources.
//   - error_string_concat: combine errors with errors.Join or %w, not string concatenation.
//   - float_equality: no floating-point equality comparisons.
//   - proto_equality: compare protocol buffer messages with proto.Equal.
//   - proto_copy: do not copy protocol buffer messages by value.
//   - proto_getter: read protocol buffer fields through their getters.
//   - testify_proto_equal: do not compare protocol buffer messages with testify's Equal.
//   - log_key_value: structured log calls use key-value pairs with constant keys.
//   - log_key_style: log keys use one naming style.
package correctness
