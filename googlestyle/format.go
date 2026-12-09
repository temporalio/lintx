package googlestyle

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

type formatVerb struct {
	verb       rune
	start, end int
	arg        int
}

// formatVerbs yields directives with byte offsets and zero-based operand
// indexes. The grammar is flags, width, precision, optional index, then
// verb. Width and precision each consume an operand when specified by *.
func formatVerbs(format string) func(func(formatVerb) bool) {
	return func(yield func(formatVerb) bool) {
		arg := 0
		for end := 0; end < len(format); {
			offset := strings.IndexByte(format[end:], '%')
			if offset < 0 {
				return
			}
			start := end + offset
			end = start + 1
			flags := strings.TrimLeft(format[end:], "#0+- ")
			end = len(format) - len(flags)
			indexed := scanFormatIndex(format, &end, &arg)
			if scanFormatSize(format, &end, &arg) {
				indexed = false
			}
			if end < len(format) && format[end] == '.' {
				end++
				indexed = scanFormatIndex(format, &end, &arg)
				if scanFormatSize(format, &end, &arg) {
					indexed = false
				}
			}
			if !indexed {
				scanFormatIndex(format, &end, &arg)
			}
			if end == len(format) {
				return
			}
			verb, size := utf8.DecodeRuneInString(format[end:])
			end += size
			if verb != '%' {
				if !yield(formatVerb{verb: verb, start: start, end: end, arg: arg}) {
					return
				}
				arg++
			}
		}
	}
}

func scanFormatIndex(format string, end, arg *int) bool {
	if *end == len(format) || format[*end] != '[' {
		return false
	}
	start := *end + 1
	next := start
	scanFormatDigits(format, &next)
	if next == len(format) || format[next] != ']' {
		return false
	}
	*end = next + 1
	index, err := strconv.ParseUint(format[start:next], 10, 31)
	if err != nil || index == 0 {
		return false
	}
	*arg = int(index) - 1
	return true
}

func scanFormatSize(format string, end, arg *int) bool {
	if *end < len(format) && format[*end] == '*' {
		*end++
		*arg++
		return true
	}
	scanFormatDigits(format, end)
	return false
}

func scanFormatDigits(format string, end *int) {
	for *end < len(format) && format[*end] >= '0' && format[*end] <= '9' {
		*end++
	}
}
