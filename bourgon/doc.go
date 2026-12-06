// Package bourgon holds analyzers for rules from Peter Bourgon's "A theory
// of modern Go", "Go for Industrial Programming" and "Logging v.
// instrumentation": goroutines that something waits for, logs that carry
// only actionable information, tests written with the standard testing
// package, and small interfaces owned by their consumers.
//
// Analyzers
//
//   - goroutine_waited: every long-running goroutine has a stop mechanism and something waits for it to exit
//   - actionable_logs: log only actionable information
//   - no_test_frameworks: don't use testing frameworks or DSLs; use the standard testing package
//   - small_consumer_interfaces: interfaces are small and owned by the consumer
package bourgon
