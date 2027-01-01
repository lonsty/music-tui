package library

import (
	"testing"
	"time"
)

func TestDurationRangeMatches(t *testing.T) {
	cases := []struct {
		dur  time.Duration
		q    string
		want bool
	}{
		// Closed range is inclusive on both ends.
		{3 * time.Minute, "3:00..6:00", true},
		{4*time.Minute + 30*time.Second, "3:00..6:00", true},
		{6 * time.Minute, "3:00..6:00", true},
		{2*time.Minute + 59*time.Second, "3:00..6:00", false},
		{6*time.Minute + time.Second, "3:00..6:00", false},
		// Seconds and h:mm:ss specs work on both sides.
		{90 * time.Second, "60..120", true},
		{61 * time.Second, "60..120", true},
		{time.Hour + 30*time.Minute, "1:00:00..2:00:00", true},
		{59 * time.Minute, "1:00:00..2:00:00", false},
		// Open-ended sides.
		{2 * time.Minute, "..2:00", true},
		{2*time.Minute + time.Second, "..2:00", false},
		{5 * time.Minute, "5:00..", true},
		{5*time.Minute - time.Second, "5:00..", false},
		{5*time.Minute + time.Second, "5:00..", true},
		{0, "..1:00", true},
		{10 * time.Second, "..", false},
		// Invalid specs match nothing.
		{90 * time.Second, "..", false},
		{90 * time.Second, "abc..2:00", false},
		{90 * time.Second, "1:00..abc", false},
		{90 * time.Second, "1:00..2:00..3:00", false},
		{90 * time.Second, "1:99..3:00", false},
		{90 * time.Second, "6:00..3:00", false},
		// Operator forms unchanged.
		{90 * time.Second, ">=1:30", true},
		{90 * time.Second, ">1:30", false},
		{90 * time.Second, "<=1:30", true},
		{90 * time.Second, "1:30", true},
		{90 * time.Second, "1:31", false},
		// Operator with range syntax is invalid.
		{90 * time.Second, ">=1:00..2:00", false},
	}
	for _, c := range cases {
		if got := durationMatches(c.dur, c.q); got != c.want {
			t.Errorf("durationMatches(%v, %q) = %v, want %v", c.dur, c.q, got, c.want)
		}
	}
}

func TestDurationRangeThroughTokenizer(t *testing.T) {
	tracks := []Track{
		{ID: "short", Title: "Short", Duration: 90 * time.Second},
		{ID: "mid", Title: "Mid", Duration: 4 * time.Minute},
		{ID: "long", Title: "Long", Duration: 10 * time.Minute},
	}
	ids := func(q string) []string {
		tokens := TokenizeSearch(q)
		flags := TokenASCIIFlags(tokens)
		var out []string
		for _, tr := range tracks {
			if TrackMatchesTokens(tr, tokens, flags) {
				out = append(out, tr.ID)
			}
		}
		return out
	}
	if got := ids("d:1:00..5:00"); len(got) != 2 || got[0] != "short" || got[1] != "mid" {
		t.Fatalf("range 1:00..5:00 = %v, want [short mid]", got)
	}
	if got := ids("-d:1:00..5:00"); len(got) != 1 || got[0] != "long" {
		t.Fatalf("negated range = %v, want [long]", got)
	}
	if got := ids("d:..2:00"); len(got) != 1 || got[0] != "short" {
		t.Fatalf("open upper = %v, want [short]", got)
	}
	if got := ids("d:5:00.."); len(got) != 1 || got[0] != "long" {
		t.Fatalf("open lower = %v, want [long]", got)
	}
	if got := ids("d:.."); len(got) != 0 {
		t.Fatalf("empty range matched %v", got)
	}
}
