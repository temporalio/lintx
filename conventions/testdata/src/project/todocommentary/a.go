package todocommentary

// TODO(a): https://t.atlassian.net/browse/AB-1
//   More context.

/* TODO(a): https://t.atlassian.net/browse/AB-1 and more */ // want "TODO commentary starts on the next line"

// TODO(a): nothing linked // want "TODO has no ticket"

// Unrelated https://x.y and more.

/* TODO(https://github.com/x/y/issues/1): and more */ // want "TODO must link a ticket, not https://github.com/x/y/issues/1"

/* TODO(https://t.atlassian.net/browse/AB-1): */ // want `write TODOs as`

/* TODO(https://t.atlassian.net/browse/AB-1): https://t.atlassian.net/browse/AB-1 */ // want "TODO commentary starts on the next line"

/* TODO(https://t.atlassian.net/browse/AB-1) */ // want `write TODOs as`
