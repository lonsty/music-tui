package library

import (
	"testing"
	"time"
)

func TestParseSearchQueryDuration(t *testing.T) {
	field, term := ParseSearchQuery("D:>=5:00")
	if field != SearchFieldDuration || term != ">=5:00" {
		t.Fatalf("ParseSearchQuery(D:>=5:00) = %v, %q", field, term)
	}
}

func TestDurationSearchMatches(t *testing.T) {
	tracks := []Track{
		{ID: "u"},
		{ID: "s30", Duration: 30 * time.Second},
		{ID: "m2", Duration: 2 * time.Minute},
		{ID: "m330", Duration: 3*time.Minute + 30*time.Second},
		{ID: "m5", Duration: 5 * time.Minute},
		{ID: "h1", Duration: time.Hour + 2*time.Minute + 3*time.Second},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"d:0", []string{"u"}},
		{"d:30", []string{"s30"}},
		{"d:2:00", []string{"m2"}},
		{"d:3:30", []string{"m330"}},
		{"d:>=5:00", []string{"m5", "h1"}},
		{"d:>5:00", []string{"h1"}},
		{"d:<2:00", []string{"u", "s30"}},
		{"d:<=30", []string{"u", "s30"}},
		{"d:1:02:03", []string{"h1"}},
		{"d:>=5:00 -d:>=1:00:00", []string{"m5"}},
		{"-d:>=5:00", []string{"u", "s30", "m2", "m330"}},
		{"d:abc", []string{}},
		{"d:1:75", []string{}},
		{"d:75:00", []string{}},
		{"d:1:2:3:4", []string{}},
		{"d:>=", []string{}},
		{"d:", []string{"u", "s30", "m2", "m330", "m5", "h1"}},
		{"d:>=2:00 d:<4:00", []string{"m2", "m330"}},
		{"d:>=2:00 t:m2", []string{}},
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
