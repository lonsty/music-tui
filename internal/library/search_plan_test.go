package library

import "testing"

// TestTrackMatchPlanMatchesLegacy verifies that the compiled plan produces
// exactly the same match decisions as the legacy per-token matcher across
// every field prefix, negation, phrase, numeric comparison/range and
// Unicode/empty-title fallback case.
func TestTrackMatchPlanMatchesLegacy(t *testing.T) {
	tracks := []Track{
		{ID: "t1", Title: "Blue in Green", Artist: "Miles Davis", AlbumArtist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", FileFormat: "FLAC", TrackNumber: "1/9", Comment: "classic", Rating: 4, Duration: 337_000_000_000},
		{ID: "t2", Title: "", Path: "/m/Blue Moon.ogg", Artist: "Bill Evans", AlbumArtist: "", Album: "Portrait", Genre: "Jazz", Year: "1960-01-01", FileFormat: "OGG", TrackNumber: "03", Rating: 2, Duration: 210_000_000_000},
		{ID: "t3", Title: "Autumn Leaves", Artist: "Cannonball", AlbumArtist: "Cannonball", Album: "Somethin' Else", Genre: "Blues", Year: "", FileFormat: "MP3", TrackNumber: "12/12", Rating: 0, Duration: 0},
		{ID: "t4", Title: "İstanbul Café", Artist: "Ünlü", AlbumArtist: "Ünlü", Album: "Türkçe", Genre: "World", Year: "1975", FileFormat: "MP3", TrackNumber: "5", Rating: 5, Duration: 61_000_000_000},
	}
	queries := []string{
		"", "blue", "BLUE", "blue moon", "blue -moon", `"kind of blue"`, "-live", "jazz",
		"s:miles", "s:davis", "a:blue", "a:portrait", "t:green", "t:Blue", "t:moon",
		"f:flac", "f:ogg", "f:mp3", "g:jazz", "g:world", "y:1959", "y:>=1960", "y:<1960",
		"y:1955..1970", "y:..1960", "y:1970..", "y:bogus", "y:>=bogus", "p:blue", "p:m/",
		"n:1", "n:03", "n:3", "n:12", "n:1/9", "c:classic", "r:4", "r:>=3", "r:<=2",
		"r:2..4", "r:..1", "r:5..", "r:bogus", "d:337", "d:>=3:00", "d:1:00..5:00",
		"d:<2:00", "d:bogus", "k:0", "k:>=1", "k:1..5", "jazz 1959", "miles -blue",
		"é", "café", "İ", "i", "ünlü", "t:é", "s:é", "-s:miles blue", "g: jazz",
	}
	playsByID := map[string]int{"t1": 3, "t2": 0, "t3": 7, "t4": 1}
	for _, raw := range queries {
		tokens := TokenizeSearch(raw)
		flags := TokenASCIIFlags(tokens)
		plan := NewTrackMatchPlan(tokens, flags)
		planNoFlags := NewTrackMatchPlan(tokens, nil)
		for _, tr := range tracks {
			plays := playsByID[tr.ID]
			want := TrackMatchesTokensPlays(tr, tokens, flags, plays)
			if got := plan.MatchPlays(tr, plays); got != want {
				t.Errorf("query %q track %s: plan=%v legacy=%v (tokens=%+v)", raw, tr.ID, got, want, tokens)
			}
			if got := planNoFlags.MatchPlays(tr, plays); got != want {
				t.Errorf("query %q track %s: plan(no flags)=%v legacy=%v", raw, tr.ID, got, want)
			}
			if got := TrackMatchesTokensPlays(tr, tokens, nil, plays); got != want {
				t.Errorf("query %q track %s: legacy(nil flags)=%v legacy=%v", raw, tr.ID, got, want)
			}
		}
	}
}

func TestContainsFoldPreHighByteFallback(t *testing.T) {
	cases := []struct {
		s, q string
		want bool
	}{
		{"Blue in Green", "blue", true},
		{"Blue in Green", "green", true},
		{"Blue in Green", "zzz", false},
		{"İstanbul", "i", true},
		{"İstanbul", "stan", true},
		{"café", "café", true},
		{"café", "café", true},
		{"aaB", "ab", true},
		{"", "a", false},
		{"a", "aa", false},
	}
	for _, tc := range cases {
		if got := ContainsFoldPre(tc.s, tc.q, IsASCII(tc.q)); got != tc.want {
			t.Errorf("ContainsFoldPre(%q, %q) = %v, want %v", tc.s, tc.q, got, tc.want)
		}
	}
}

func TestTrackMatchPlanNeedsPlays(t *testing.T) {
	cases := []struct {
		query string
		want  bool
	}{
		{"", false},
		{"blue", false},
		{"s:miles t:green", false},
		{"-k:0", true},
		{"k:>=1", true},
		{"blue k:2", true},
	}
	for _, tc := range cases {
		tokens := TokenizeSearch(tc.query)
		plan := NewTrackMatchPlan(tokens, TokenASCIIFlags(tokens))
		if got := plan.NeedsPlays(); got != tc.want {
			t.Errorf("NeedsPlays(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
	var nilPlan *TrackMatchPlan
	if nilPlan.NeedsPlays() {
		t.Fatal("nil plan NeedsPlays = true")
	}
}

func TestMatchPlaysPtrMatchesValueMatcher(t *testing.T) {
	tracks := []Track{
		{ID: "t1", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Year: "1959", Rating: 4},
		{ID: "t2", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", Year: "", Rating: 0},
		{ID: "t3", Title: "", Path: "/m/Blue Moon.ogg", Artist: "Bill Evans", Album: "Portrait", Year: "1960-01-01", Rating: 2},
	}
	for _, q := range []string{"blue", "t:green", "s:bill", "k:>=1", "r:2..4", "y:1959", "blue -moon"} {
		tokens := TokenizeSearch(q)
		plan := NewTrackMatchPlan(tokens, TokenASCIIFlags(tokens))
		for i := range tracks {
			for _, plays := range []int{0, 1, 5} {
				want := plan.MatchPlays(tracks[i], plays)
				if got := plan.MatchPlaysPtr(&tracks[i], plays); got != want {
					t.Errorf("%q track %s plays %d: ptr=%v value=%v", q, tracks[i].ID, plays, got, want)
				}
			}
		}
	}
}
