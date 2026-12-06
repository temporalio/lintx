// Package edwards holds analyzers for rules from Alex Edwards's books "Let's
// Go" and "Let's Go Further": servers and clients with timeouts, no default
// serve mux, request bodies decoded strictly, database calls with contexts,
// one helper for server errors, and dependencies injected rather than
// global.
//
// Analyzers
//
//   - server_timeouts: every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout
//   - no_listen_and_serve: no http.ListenAndServe or http.ListenAndServeTLS package functions
//   - client_timeout: no http.Get, http.Post or http.DefaultClient; use a client with a timeout
//   - no_default_mux: no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux
//   - disallow_unknown_fields: JSON decoders of request bodies call DisallowUnknownFields()
//   - trailing_json: after decoding, check for trailing data (a second Decode returns io.EOF)
//   - db_context: database calls use the *Context variants with a deadline
//   - server_error_helper: server errors go through one central helper that logs details and hides them from the client
//   - no_global_dependencies: dependencies live on an application struct, injected rather than global
package edwards
