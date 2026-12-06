// Package hygiene holds analyzers for general Go hygiene rules: goto and
// marker comments, repeated string literals, concurrency pitfalls around
// channels and locks, and test and benchmark conventions.
//
// Analyzers
//
//   - no_goto: no goto
//   - marker_comments: no XXX, HACK or BUG markers in comments
//   - repeated_strings: no string literal repeated three or more times in a package
//   - select_done: every blocking select also waits on ctx.Done()
//   - goroutine_send: goroutines send on buffered channels or select on ctx.Done()
//   - lock_blocking: no lock held across a blocking call
//   - lock_order: functions taking several locks document the lock order
//   - black_box_tests: black-box tests use an external _test package
//   - test_ports: no hardcoded ports in tests
//   - test_paths: no hardcoded or hand-made temporary paths in tests
//   - benchmark_loop: benchmarks use b.Loop() or reset the timer correctly
package hygiene
