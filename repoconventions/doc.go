// Package repoconventions checks conventions of Temporal's Go code about
// build tags, signatures and time skipping: which files carry the
// integration build tag, how split signatures are laid out, and how logical
// and physical timestamps are kept apart when time is skipped.
//
// The build-tag rules also check the files of a package that the build
// excludes, which they read from disk. golangci-lint loads no directory
// whose files the build excludes all, so those files are not checked.
//
// Its analyzers, each named after its rule, with the summary its
// documentation starts with:
//
//   - integration_tag_tests_only: the integration build tag is used only on test files
//   - docker_tests_tagged: a test that needs Docker carries the integration build tag
//   - signature_layout: a split signature has every parameter on one line or one parameter per line
//   - time_domain_mixing: no arithmetic or comparison between logical and physical timestamps
//   - shard_addtasks_converted: ShardContext.AddTasks needs an explicit logical-to-physical conversion
//   - skipped_duration_once: subtract AccumulatedSkippedDuration exactly once per value
//   - historical_offset: convert a historical timestamp with the offset recorded at that time
package repoconventions
