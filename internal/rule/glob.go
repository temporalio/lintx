package rule

import (
	"fmt"
	"path"
	"strings"
)

// separator divides the segments of a slash-separated path.
const separator = "/"

// Glob is a slash-separated path pattern. A "**" segment matches zero or
// more whole segments; any other segment follows [path.Match].
type Glob string

// Match reports whether the slash-separated path name matches the pattern.
// A malformed segment never matches.
func (g Glob) Match(name string) bool {
	return matchSegments(strings.Split(string(g), separator), strings.Split(name, separator))
}

func matchSegments(patterns, names []string) bool {
	for len(patterns) > 0 {
		if patterns[0] == "**" {
			for skip := 0; skip <= len(names); skip++ {
				if matchSegments(patterns[1:], names[skip:]) {
					return true
				}
			}
			return false
		}
		if len(names) == 0 {
			return false
		}
		if matched, err := path.Match(patterns[0], names[0]); err != nil || !matched {
			return false
		}
		patterns, names = patterns[1:], names[1:]
	}
	return len(names) == 0
}

// Validate reports a segment of the pattern that is malformed, which would
// never match.
func (g Glob) Validate() error {
	for _, segment := range strings.Split(string(g), separator) {
		if _, err := path.Match(segment, ""); err != nil && segment != "**" {
			return fmt.Errorf("glob %q: segment %q is malformed", string(g), segment)
		}
	}
	return nil
}

// MatchAny reports whether name matches any of the globs.
func MatchAny(globs []Glob, name string) bool {
	for _, glob := range globs {
		if glob.Match(name) {
			return true
		}
	}
	return false
}
