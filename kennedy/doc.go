// Package kennedy holds analyzers for rules from Bill Kennedy's teaching at
// Ardan Labs (Ultimate Go and the Service repository): consistent value or
// pointer semantics, layered imports, foundation packages that do not log,
// and only main shutting the program down. The exit rule exempts logger
// Fatal methods.
//
// Its analyzers, each named after its rule, with the summary its
// documentation starts with:
//
//   - consistent_semantics: each type uses value semantics or pointer semantics, never both
//   - layer_direction: imports go down the layers api, app, business, foundation, never up
//   - no_same_layer_imports: packages in the same layer do not import each other
//   - foundation_no_logging: foundation packages do not log
//   - only_main_exits: only func main shuts the program down
package kennedy
