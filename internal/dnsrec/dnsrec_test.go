package dnsrec

import (
	"reflect"
	"testing"
)

const sample = `a @ 192.0.2.1
a * 192.0.2.1
mx mail.example.com. 10
txt @ "v=spf1 include:example.net ~all"`

func TestParseKeepsValueWithSpaces(t *testing.T) {
	recs := Parse(sample)
	if len(recs) != 4 {
		t.Fatalf("got %d records", len(recs))
	}
	if got := recs[3].Value; got != `"v=spf1 include:example.net ~all"` {
		t.Errorf("txt value = %q", got)
	}
	if Format(recs) != sample {
		t.Errorf("round trip changed the text:\n%s", Format(recs))
	}
}

func TestParseKeepsOddLinesVerbatim(t *testing.T) {
	text := "a @ 192.0.2.1\n\nweird"
	if got := Format(Parse(text)); got != text {
		t.Errorf("round trip = %q", got)
	}
}

func TestAddIsIdempotent(t *testing.T) {
	recs := Parse(sample)
	recs, changed := Add(recs, Record{Type: "A", Name: "www", Value: "192.0.2.2"})
	if !changed || len(recs) != 5 || recs[4].Line() != "a www 192.0.2.2" {
		t.Fatalf("add failed: %v", recs)
	}
	if _, changed := Add(recs, Record{Type: "a", Name: "www", Value: "192.0.2.2"}); changed {
		t.Error("adding the same record twice changed the zone")
	}
}

func TestRemove(t *testing.T) {
	kept, removed := Remove(Parse(sample), "a", "*", "")
	if len(removed) != 1 || len(kept) != 3 {
		t.Fatalf("removed=%v kept=%v", removed, kept)
	}
	_, removed = Remove(Parse(sample), "a", "@", "192.0.2.9")
	if len(removed) != 0 {
		t.Error("value mismatch must not remove")
	}
}

func TestSetReplacesInPlace(t *testing.T) {
	out, replaced := Set(Parse(sample), Record{Type: "a", Name: "@", Value: "192.0.2.5"})
	if len(replaced) != 1 || out[0].Line() != "a @ 192.0.2.5" || len(out) != 4 {
		t.Fatalf("set: %v", out)
	}
}

func TestDiff(t *testing.T) {
	removed, added := Diff("a @ 1\na www 1", "a @ 1\na www 2\n")
	if !reflect.DeepEqual(removed, []string{"a www 1"}) || !reflect.DeepEqual(added, []string{"a www 2"}) {
		t.Errorf("removed=%v added=%v", removed, added)
	}
}
