// Package dnsrec parses and edits the "records" text that Value Domain uses
// for DNS settings (PUT /domains/{domain}/dns, PUT /freedns/{domain}).
//
// The API has no per-record endpoints: the whole zone is one string, one
// record per line, "<type> <name> <value>" — for example
//
//	a @ 192.0.2.1
//	a www 192.0.2.1
//	mx mail.example.com. 10
//	txt @ "v=spf1 include:example.net ~all"
//
// and every PUT replaces all of it. Adding or removing one record therefore
// means reading the current text, editing it and sending it back. This package
// does the editing while leaving every line it was not asked to touch
// byte-for-byte as it was.
package dnsrec

import (
	"fmt"
	"strings"
)

// Record is one line of the records text. Lines that do not have at least
// three fields (blank lines, anything unexpected) are kept verbatim in Raw
// with Type empty, so a round trip never loses them.
type Record struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	Raw   string `json:"-"`
}

// Line renders the record the way the API expects it.
func (r Record) Line() string {
	if r.Type == "" {
		return r.Raw
	}
	return strings.ToLower(r.Type) + " " + r.Name + " " + r.Value
}

// Parse splits the records text into lines. The value is everything after the
// second field, so TXT values containing spaces survive.
func Parse(text string) []Record {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var out []Record
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		out = append(out, parseLine(line))
	}
	return out
}

func parseLine(line string) Record {
	trimmed := strings.TrimSpace(line)
	typ, rest, ok := cutField(trimmed)
	if !ok {
		return Record{Raw: line}
	}
	name, value, ok := cutField(rest)
	if !ok || strings.TrimSpace(value) == "" {
		return Record{Raw: line}
	}
	return Record{Type: strings.ToLower(typ), Name: name, Value: strings.TrimSpace(value), Raw: line}
}

func cutField(s string) (field, rest string, ok bool) {
	s = strings.TrimLeft(s, " \t")
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return s, "", false
	}
	return s[:i], strings.TrimLeft(s[i:], " \t"), true
}

// Format joins records back into the text the API takes.
func Format(recs []Record) string {
	lines := make([]string, 0, len(recs))
	for _, r := range recs {
		lines = append(lines, r.Line())
	}
	return strings.Join(lines, "\n")
}

// Known lists common record types. It is used only to warn about likely
// typos; the API is the final judge, so an unknown type is never rejected here.
var Known = map[string]bool{
	"a": true, "aaaa": true, "cname": true, "mx": true, "txt": true,
	"ns": true, "srv": true, "caa": true, "https": true, "svcb": true,
	"redirect": true, "redirect2": true, "redirect3": true, "ptr": true,
}

// Match reports whether r matches type and name (case-insensitively for the
// type) and, when value is non-empty, the value as well.
func Match(r Record, typ, name, value string) bool {
	if r.Type == "" || !strings.EqualFold(r.Type, typ) || r.Name != name {
		return false
	}
	return value == "" || r.Value == value
}

// Add appends a record unless an identical one exists. It reports whether
// anything changed.
func Add(recs []Record, rec Record) ([]Record, bool) {
	for _, r := range recs {
		if Match(r, rec.Type, rec.Name, rec.Value) {
			return recs, false
		}
	}
	rec.Type = strings.ToLower(rec.Type)
	return append(recs, rec), true
}

// Remove deletes the records matching type/name (and value, when given). It
// returns the remaining records and the removed ones.
func Remove(recs []Record, typ, name, value string) (kept, removed []Record) {
	for _, r := range recs {
		if Match(r, typ, name, value) {
			removed = append(removed, r)
			continue
		}
		kept = append(kept, r)
	}
	return kept, removed
}

// Set replaces every record of type/name with a single new value, adding it if
// none existed. It returns the new records and the ones it replaced.
func Set(recs []Record, rec Record) (out, replaced []Record) {
	rec.Type = strings.ToLower(rec.Type)
	inserted := false
	for _, r := range recs {
		if Match(r, rec.Type, rec.Name, "") {
			replaced = append(replaced, r)
			if !inserted {
				out = append(out, rec)
				inserted = true
			}
			continue
		}
		out = append(out, r)
	}
	if !inserted {
		out = append(out, rec)
	}
	return out, replaced
}

// Diff returns the lines only in before (removed) and only in after (added),
// in their original order. Duplicate lines are compared by count.
func Diff(before, after string) (removed, added []string) {
	count := func(lines []string) map[string]int {
		m := map[string]int{}
		for _, l := range lines {
			m[l]++
		}
		return m
	}
	b, a := lines(before), lines(after)
	cb, ca := count(b), count(a)
	seen := map[string]int{}
	for _, l := range b {
		seen[l]++
		if seen[l] > ca[l] {
			removed = append(removed, l)
		}
	}
	seen = map[string]int{}
	for _, l := range a {
		seen[l]++
		if seen[l] > cb[l] {
			added = append(added, l)
		}
	}
	return removed, added
}

func lines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		out = append(out, strings.TrimRight(l, " \t"))
	}
	return out
}

// Validate checks a record before it is sent and returns a readable error for
// the mistakes agents actually make.
func Validate(rec Record) error {
	if rec.Type == "" || rec.Name == "" || rec.Value == "" {
		return fmt.Errorf("レコードには タイプ・名前・値 の3つが要ります（例: a www 192.0.2.1）")
	}
	if strings.ContainsAny(rec.Name+rec.Value, "\n\r") {
		return fmt.Errorf("名前と値に改行は入れられません")
	}
	return nil
}
