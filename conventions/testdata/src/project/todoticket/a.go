package todoticket

// TODO(a): https://example.atlassian.net/browse/AB-123

/* TODO(a): https://github.com/x/y/issues/1 */ // want "TODO must link a ticket, not https://github.com/x/y/issues/1"

// TODO(a): no link here // want "TODO has no ticket"

// See https://example.com for details.

/* TODO(a): the http docs, https:// alone, then https://github.com/z */ // want "TODO must link a ticket, not https://github.com/z"

/* TODO(a): http://x.atlassian.net/browse/AB-1 */ // want "TODO must link a ticket, not http://x.atlassian.net/browse/AB-1"

/* TODO(a): ends with http:// */ // want "TODO has no ticket"

/* TODO(https://github.com/temporalio/temporal/issues/1021): retry here */ // want `TODO must link a ticket, not https://github.com/temporalio/temporal/issues/1021$`

// TODO (https://example.atlassian.net/browse/AB-7): a ticket as owner // want "TODO commentary starts on the next line"

/* TODO(https://en.wikipedia.org/wiki/Count_(sketch)): nested */ // want `not https://en.wikipedia.org/wiki/Count_\(sketch\)$`

/* TODO(alex): https://github.com/x/y/pull/2) */ // want `not https://github.com/x/y/pull/2\)$`

/* TODO(unclosed https://github.com/x/y/issues/3 */ // want `TODO must name someone`

/* TODO(https://github.com/x/y/issues/4 alex): */ // want `not https://github.com/x/y/issues/4$`
