package library

import (
	"testing"
	"time"
)

func TestYearSearchComparisonsAndRanges(t *testing.T) {
	cases := []struct {
		year string
		q    string
		want bool
	}{
		// Plain substring matching is unchanged.
		{"1959", "59", true},
		{"1959-01-15", "1959", true},
		{"", "1959", false},
		{"unknown", "unknown", true},
		// Closed ranges with both sides.
		{"1990", "1990..1999", true},
		{"1995", "1990..1999", true},
		{"1999", "1990..1999", true},
		{"1989", "1990..1999", false},
		{"2000", "1990..1999", false},
		{"1995-06-01", "1990..1999", true},
		// Open-ended ranges.
		{"1979", "..1979", true},
		{"1980", "..1979", false},
		{"2000", "2000..", true},
		{"1999", "2000..", false},
		// Comparisons.
		{"1990", ">=1990", true},
		{"1989", ">=1990", false},
		{"1990", ">1990", false},
		{"1991", ">1990", true},
		{"1999", "<=1999", true},
		{"2000", "<=1999", false},
		{"1999", "<1999", false},
		{"1998", "<1999", true},
		{"2005-03-08", ">=2000", true},
		// Empty or unparseable track year never satisfies numeric forms.
		{"", ">=1900", false},
		{"", "1990..1999", false},
		{"unknown", "..9999", false},
		// Invalid specs match nothing.
		{"1995", "..", false},
		{"1995", "abc..1999", false},
		{"1995", "1990..abc", false},
		{"1995", "1990..1995..2000", false},
		{"1995", ">=abcd", false},
		{"1995", ">=", false},
		{"1995", "1995-xx", false},
		{"1995", "1990-1999", false},
		{"1995", ">=1990..2000", false},
	}
	for _, c := range cases {
		tr := Track{Title: "T", Year: c.year}
		if got := MatchTrackQuery(tr, "y:"+c.q); got != c.want {
			t.Errorf("y:%s on year %q = %v, want %v", c.q, c.year, got, c.want)
		}
	}
	// Negated year range excludes matching tracks.
	if MatchTrackQuery(Track{Year: "1995"}, "y:1990..1999 -y:1995..1995") {
		t.Error("negated year range did not exclude 1995")
	}
	if MatchTrackQuery(Track{Year: "2001"}, "y:1990..1999 -y:1995..1995") {
		// 2001 never matches the positive range, so the query is false.
		t.Error("outside positive range unexpectedly matched")
	}
}

func TestRatingSearchRanges(t *testing.T) {
	cases := []struct {
		rating int
		q      string
		want   bool
	}{
		{2, "2..3", true},
		{3, "2..3", true},
		{1, "2..3", false},
		{4, "2..3", false},
		{0, "..1", true},
		{2, "..1", false},
		{4, "4..", true},
		{3, "4..", false},
		{5, ">=4", true},
		{3, ">=4", false},
		{3, "3", true},
		{2, "3", false},
		// Out-of-range bounds clamp? No: range specs reject values outside 0..5.
		{5, "4..9", false},
		{0, "..", false},
		{3, "abc..3", false},
		{3, "1..2..3", false},
		{3, "3..1", false},
		{3, ">=1..3", false},
	}
	for _, c := range cases {
		tr := Track{Title: "T", Rating: c.rating}
		if got := MatchTrackQuery(tr, "r:"+c.q); got != c.want {
			t.Errorf("r:%s on rating %d = %v, want %v", c.q, c.rating, got, c.want)
		}
	}
	// Combined with duration range and negation through the tokenizer.
	tr := Track{Title: "T", Rating: 3, Year: "1995", Duration: 4 * time.Minute}
	if !MatchTrackQuery(tr, "r:2..3 y:1990..1999 d:3:00..6:00") {
		t.Error("combined range query did not match")
	}
	if MatchTrackQuery(tr, "r:2..3 -r:3") {
		t.Error("negated rating 3 did not exclude")
	}
}
