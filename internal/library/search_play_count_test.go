package library

import "testing"

func TestParseSearchQueryPlayCount(t *testing.T) {
	field, term := ParseSearchQuery("K:>=5")
	if field != SearchFieldPlayCount || term != ">=5" {
		t.Fatalf("ParseSearchQuery(K:>=5) = %v, %q", field, term)
	}
}

func TestPlayCountSearchMatches(t *testing.T) {
	tracks := []Track{
		{ID: "p0", Title: "Never"},
		{ID: "p1", Title: "Once"},
		{ID: "p3", Title: "Thrice"},
		{ID: "p7", Title: "Seven"},
	}
	plays := map[string]int{"p1": 1, "p3": 3, "p7": 7}
	cases := []struct {
		query string
		want  []string
	}{
		{"k:0", []string{"p0"}},
		{"k:3", []string{"p3"}},
		{"k:>=3", []string{"p3", "p7"}},
		{"k:>3", []string{"p7"}},
		{"k:<=1", []string{"p0", "p1"}},
		{"k:<1", []string{"p0"}},
		{"k:1..3", []string{"p1", "p3"}},
		{"k:..1", []string{"p0", "p1"}},
		{"k:3..", []string{"p3", "p7"}},
		{"k:>=2 -k:7", []string{"p3"}},
		{"-k:0", []string{"p1", "p3", "p7"}},
		{"k:0 t:never", []string{"p0"}},
		{"k:abc", []string{}},
		{"k:>=", []string{}},
		{"k:-1", []string{}},
		{"k:3..1", []string{}},
		{"k:..", []string{}},
		{"k:1..3..5", []string{}},
		{"k:", []string{"p0", "p1", "p3", "p7"}},
		{"k:1..x", []string{}},
	}
	for _, tc := range cases {
		var got []string
		for _, tr := range tracks {
			if MatchTrackQueryPlays(tr, tc.query, plays[tr.ID]) {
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

func TestPlayCountSearchWithoutStatsCountsAsZero(t *testing.T) {
	tr := Track{ID: "x", Title: "Any"}
	if !MatchTrackQuery(tr, "k:0") {
		t.Fatal("k:0 should match when no play statistics are supplied (zero plays)")
	}
	if MatchTrackQuery(tr, "k:>=1") {
		t.Fatal("k:>=1 must not match when no play statistics are supplied")
	}
	if MatchTrackQuery(tr, "-k:0") {
		t.Fatal("-k:0 must not match when no play statistics are supplied")
	}
	if !MatchTrackQueryPlays(tr, "k:0", -2) {
		t.Fatal("negative play counts must be treated as zero")
	}
}

func TestQueryHasPlayCount(t *testing.T) {
	for q, want := range map[string]bool{
		"k:1":       true,
		"a:x k:>=2": true,
		"-k:0":      true,
		"k:":        false,
		"a:x":       false,
		"nothing":   false,
		"\"k:1\"":   true,
		"k: 1":      true,
		"t:k:1":     false,
		"x:1 k:2":   true,
		"":          false,
	} {
		if got := QueryHasPlayCount(q); got != want {
			t.Errorf("QueryHasPlayCount(%q) = %v, want %v", q, got, want)
		}
	}
}
