package library

import "testing"

func TestParseSearchQueryRating(t *testing.T) {
	field, term := ParseSearchQuery("R:>=4")
	if field != SearchFieldRating || term != ">=4" {
		t.Fatalf("ParseSearchQuery(R:>=4) = %v, %q", field, term)
	}
}

func TestRatingSearchMatches(t *testing.T) {
	tracks := []Track{
		{ID: "u", Title: "Unrated"},
		{ID: "r1", Title: "One", Rating: 1},
		{ID: "r3", Title: "Three", Rating: 3},
		{ID: "r5", Title: "Five", Rating: 5},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"r:3", []string{"r3"}},
		{"r:0", []string{"u"}},
		{"r:>=3", []string{"r3", "r5"}},
		{"r:>3", []string{"r5"}},
		{"r:<=1", []string{"u", "r1"}},
		{"r:<1", []string{"u"}},
		{"r:>=4 -r:5", []string{}},
		{"-r:>=3", []string{"u", "r1"}},
		{"r:abc", []string{}},
		{"r:>=", []string{}},
		{"r:", []string{"u", "r1", "r3", "r5"}},
		{"r:9", []string{"r5"}},
		{"r:>=9", []string{"r5"}},
		{"r:<=9", []string{"u", "r1", "r3", "r5"}},
		{"r:>=2 t:five", []string{"r5"}},
	}
	for _, tc := range cases {
		var got []string
		for _, tr := range tracks {
			if MatchTrackQuery(tr, tc.query) {
				got = append(got, tr.ID)
			}
		}
		if len(got) != len(tc.want) {
			t.Errorf("query %q matched %v, want %v", tc.query, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("query %q matched %v, want %v", tc.query, got, tc.want)
				break
			}
		}
	}
}

func TestRatingSearchClampsOutOfRangeTrackRating(t *testing.T) {
	tr := Track{ID: "x", Rating: 9}
	if !MatchTrackQuery(tr, "r:5") || !MatchTrackQuery(tr, "r:>=5") {
		t.Fatal("rating 9 should clamp to 5 for matching")
	}
	if MatchTrackQuery(Track{ID: "neg", Rating: -2}, "r:>0") {
		t.Fatal("negative rating should clamp to 0")
	}
}
