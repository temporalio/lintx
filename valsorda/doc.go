// Package valsorda holds analyzers for Filippo Valsorda's security rules:
// constant-time comparison of secrets, no home-made or unapproved
// cryptography, and no hand-seeded random generators.
//
// Several rules decide what is security-sensitive from names. A name is
// split into lower-case words at underscores and case changes ("APIKey"
// becomes "api", "key"), and it is sensitive when one of its words, or two
// adjacent words joined, is in the rule's word list.
package valsorda
