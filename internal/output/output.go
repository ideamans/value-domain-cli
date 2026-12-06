// Package output renders command results.
//
// The contract, stated once here and never broken: stdout carries the result
// and nothing else, stderr carries notices and errors, text is for humans and
// json is the only format safe to parse.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Format is the value of --format.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// Formats lists the accepted values, in help-text order.
var Formats = []string{string(FormatText), string(FormatJSON)}

// Parse validates a --format value.
func Parse(s string) (Format, error) {
	switch Format(s) {
	case FormatText, FormatJSON:
		return Format(s), nil
	default:
		return "", fmt.Errorf("--format には %s のいずれかを指定してください（指定値: %q）", strings.Join(Formats, " か "), s)
	}
}

// JSON writes v as indented JSON. Map keys are sorted by encoding/json, so
// output is deterministic.
func JSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// Table writes aligned columns. Cells are never truncated — an agent parsing a
// truncated table produces plausible nonsense — but only json is documented as
// parseable.
func Table(w io.Writer, headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = width(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && width(cell) > widths[i] {
				widths[i] = width(cell)
			}
		}
	}

	writeRow := func(cells []string) {
		var b strings.Builder
		for i, cell := range cells {
			if i > 0 {
				b.WriteString("  ")
			}
			b.WriteString(cell)
			if i < len(cells)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-width(cell)))
			}
		}
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
	}

	writeRow(headers)
	sep := make([]string, len(headers))
	for i := range headers {
		sep[i] = strings.Repeat("-", widths[i])
	}
	writeRow(sep)
	for _, row := range rows {
		writeRow(row)
	}
}

// KeyValue writes "key: value" pairs in the given order.
func KeyValue(w io.Writer, pairs [][2]string) {
	max := 0
	for _, p := range pairs {
		if width(p[0]) > max {
			max = width(p[0])
		}
	}
	for _, p := range pairs {
		if p[1] == "" {
			continue
		}
		fmt.Fprintf(w, "%s%s  %s\n", p[0]+":", strings.Repeat(" ", max-width(p[0])), p[1])
	}
}

// SortedKeys returns a map's keys in sorted order, for deterministic output.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Notice writes an advisory line to stderr, where it cannot corrupt piped
// output.
func Notice(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Time renders a Unix timestamp in the local time zone. Zero means
// "unset" throughout the API , so it
// renders as an empty string rather than 1970.
func Time(unix int64) string {
	if unix == 0 {
		return ""
	}
	return time.Unix(unix, 0).Local().Format("2006-01-02 15:04:05")
}

// width counts display columns, treating CJK characters as two so Japanese
// room names do not break the alignment.
func width(s string) int {
	n := 0
	for _, r := range s {
		if isWide(r) {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func isWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0xA4CF, // CJK radicals .. Yi
		r >= 0xAC00 && r <= 0xD7A3, // Hangul syllables
		r >= 0xF900 && r <= 0xFAFF, // CJK compatibility ideographs
		r >= 0xFE30 && r <= 0xFE6F, // CJK compatibility forms
		r >= 0xFF00 && r <= 0xFF60, // full-width forms
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x20000 && r <= 0x3FFFD:
		return true
	}
	return false
}

// Truncate shortens s to at most n runes, appending an ellipsis. Used only for
// text output; json always carries the full value.
func Truncate(s string, n int) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", " "), "\n", " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	runes := []rune(s)
	return string(runes[:n]) + "…"
}
