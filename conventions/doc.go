// Package conventions implements Temporal's conventions for building
// components: how mutexes guard fields, how goroutines follow a component's
// lifecycle, how TODO and CONSIDER comments are written, how constructors
// and options structs look, how inputs are validated, where protocol
// buffers may be used, how packages are laid out, and how Pebble is
// iterated.
//
// The rules apply to every package and file, like every other rule; a
// repository that wants them only in part of its tree exempts the rest in
// its configuration. Rules about specific paths or packages, such as an
// import boundary, take them as settings, which are the analyzers' flags.
//
// Analyzers
//
//   - mutex_embedded_in_mu: a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type
//   - no_named_mutex: no named mutex fields
//   - guarded_fields_in_mu: every field the mutex guards is inside mu
//   - unguarded_fields_outside_mu: unguarded, immutable fields are outside mu
//   - mu_read_needs_lock: a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked
//   - mu_write_needs_lock: a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked
//   - locked_caller_holds_lock: a *Locked function is called only while holding the write lock
//   - rlocked_caller_holds_lock: a *RLocked function is called only while holding either lock
//   - locked_no_relock: a *Locked or *RLocked method does not lock or unlock its own receiver's mu
//   - locked_suffix_earned: a function with the Locked or RLocked suffix touches fields inside mu
//   - lock_unlock_paired: every Lock() or RLock() has a matching Unlock() or RUnlock()
//   - goroutine_lifecycle_ctx: a goroutine owned by a lifecycle component receives its lifecycleCtx
//   - goroutine_owner_has_lifecycle: a type that starts goroutines holds a lifecycleCtx
//   - lifecycle_constructor_ctx: a lifecycle component's constructor takes lifecycleCtx context.Context first
//   - no_bare_go: no unbounded goroutine creation; use the bounded goroutine pool
//   - goroutine_pool_arguments: a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler
//   - recoverable_error_returned: a recoverable operational error is returned, never Fatal, DPanic or panic
//   - no_panic_with_logger: no panic() in production code where a logger's DPanic is available
//   - todo_format: a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it
//   - consider_format: a CONSIDER reads CONSIDER(<name>): <description>
//   - constructor_required: a struct that isn't simple data has a New constructor
//   - required_params_positional: required parameters are positional, never fields of an Options struct
//   - options_struct_name: the Options struct is named {Component}Options
//   - options_file: the Options struct lives in {component}_options.go
//   - options_field_doc: every Options field has a doc comment
//   - options_ensure_defaults: every Options struct has a private ensureDefaults()
//   - ensure_defaults_first: ensureDefaults() is called at the start of the constructor
//   - options_pointer_tristate: a pointer field in Options is only for a genuine three-state value
//   - validated_constructor_error: a constructor of a type with invariants returns (T, error)
//   - constructor_rejects_malformed: a constructor's non-nil error means the value is unusable
//   - validate_method: a type validated at construction exposes Validate() error
//   - constructor_calls_validate: the constructor calls Validate() or shares its code
//   - proto_conversion_error: converting from proto to POGO returns an error
//   - critical_private_fields: a critical type has private fields with accessors that keep it valid
//   - core_api_no_proto: core interfaces and exported functions take and return POGOs, not protos
//   - proto_import_edge: proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go
//   - proto_convert_location: proto-to-POGO conversion functions live in <component>/v1/convert.go
//   - proto_time_unix_nanos: proto time fields convert only with time.Unix(0, ns) and t.UnixNano()
//   - field_accessors_only: fields that have accessors are read through them, not directly
//   - types_minimal_imports: types.go imports no implementation packages
//   - no_component_cycles: no import cycles between components; shared types go in the root types.go
//   - import_boundary: packages inside an API boundary import nothing else of the tree around it
//   - pebble_iter_context: Pebble iteration uses NewIterWithContext
//   - pebble_no_context_wrapper: wrappers around Pebble get, set and delete take no context
package conventions
