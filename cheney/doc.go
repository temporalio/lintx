// Package cheney holds analyzers for rules from Dave Cheney's "Practical
// Go", "Don't just check errors, handle them gracefully", "Let's talk about
// logging", "Functional options for friendly APIs" and his writing on
// concurrency: names and comments that say what code means, APIs that are
// hard to misuse, errors handled once and asserted for behaviour, and
// goroutines whose lifetime the caller controls.
//
// Analyzers
//
//   - no_type_in_name: don't name variables after their types
//   - consistent_parameter_names: don't change a variable's name between functions for the same concept
//   - distinct_adjacent_parameters: APIs must be hard to misuse: no two adjacent parameters of the same type
//   - comment_why_not_what: comments explain why, not what
//   - rewrite_not_apologize: don't comment bad code; rewrite it
//   - name_not_comment: a better name for a variable is hiding in its comment
//   - return_early: return early: guard clauses, not nested ifs
//   - no_nil_arguments: don't take nil as a meaningful argument
//   - variadic_parameters: prefer variadic ...T over []T parameters when callers usually pass a few items
//   - narrow_parameters: functions require only the behaviour they use: accept the narrowest interface
//   - useful_zero_value: make the zero value useful
//   - functional_options: use functional options for optional configuration
//   - info_debug_only: use only two log levels, Info and Debug
//   - handle_errors_once: handle an error once: either log it or return it, never both
//   - wrap_errors: wrap errors with context when returning them up a layer
//   - no_error_text_inspection: never inspect err.Error() text
//   - no_exported_sentinel_errors: avoid sentinel errors as API
//   - assert_error_behaviour: assert errors for behaviour, not type
//   - goroutine_exit: never start a goroutine without knowing when it will stop
//   - synchronous_api: leave concurrency to the caller: exported functions are synchronous
//   - no_self_wait: if a function waits on its own goroutine, do the work directly
//   - no_nil_channel: don't send to or receive from a nil channel
//   - sender_closes: only the sender closes a channel
package cheney
