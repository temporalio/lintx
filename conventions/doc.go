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
package conventions
