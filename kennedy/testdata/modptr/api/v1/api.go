// Package api is imported by a path that ends in its major version.
package api

// Thing is used by the consumer package.
type Thing interface{ Do() }

// Spare is not used anywhere.
type Spare interface{ Do() } // want `interface Spare is neither used nor implemented in its own package`
