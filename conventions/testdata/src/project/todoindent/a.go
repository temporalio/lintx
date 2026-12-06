package todoindent

// TODO(alice): https://example.atlassian.net/browse/AB-123
//   More context.
//   Even more context.
//
// Unrelated text.

// TODO(alice): https://example.atlassian.net/browse/AB-1
// Not indented. // want `indent TODO commentary by at least two spaces after //`
//  Two spaces are enough.
/* A block comment in the group is commentary too. */ // want `indent TODO commentary`

// TODO: fix this. // want `TODO must name someone who knows about it: TODO\(<name>\)`

// TODO(bob): https://example.atlassian.net/browse/AB-2 trailing words // want `TODO commentary starts on the next line`

// TODOS are not annotations.

// TODOa
// TODO_

// TODO@ // want `TODO must name someone`

// TODO // want `TODO must name someone`

// TODO(carol): https://example.atlassian.net/browse/AB-3
// CONSIDER(carol): the commentary ends at another annotation.

// TODO(dave): https://example.atlassian.net/browse/AB-4
// TODO(dave): https://example.atlassian.net/browse/AB-5

/* TODO block comments are checked too. */ // want `TODO must name someone`

/*
	TODO(erin): https://example.atlassian.net/browse/AB-6
*/

// See the TODO below; mentions in the middle are not annotations.
const X = 1

/* TODO (a): https://example.atlassian.net/browse/AB-1 */ // want `write TODOs as "TODO\(<name>\): <ticket URL>"`

/* TODO(a b): https://example.atlassian.net/browse/AB-1 */ // want `write TODOs as`

/* TODO(a(b): https://example.atlassian.net/browse/AB-1 */ // want `write TODOs as`

/* TODO(a)https://example.atlassian.net/browse/AB-1 */ // want `write TODOs as`

/* TODO(a):  https://example.atlassian.net/browse/AB-1 */ // want `write TODOs as`

/* TODO(a): https://example.atlassian.net/browse/AB-1 */

/* TODO(a): https://example.atlassian.net/browse/C-1 */ // want `TODO must link a ticket, not https://example.atlassian.net/browse/C-1`

/* TODO(a): https://example.atlassian.net/browse/AZ_-1 */ // want `TODO must link a ticket`

/* TODO(a): https://example.atlassian.net/browse/Q9-12 */

const Y = 2
