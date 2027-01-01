package library

import (
	"strings"
	"testing"
	"time"
)

func TestSortLastPlayedOrderAndNeverPlayedLast(t *testing.T) {
	if SortOrderKey(SortLastPlayed) != "last_played" {
		t.Fatalf("SortOrderKey(SortLastPlayed) = %q, want last_played", SortOrderKey(SortLastPlayed))
	}
	if ParseSortOrder("last_played") != SortLastPlayed {
		t.Fatalf("ParseSortOrder(last_played) = %v", ParseSortOrder("last_played"))
	}
	mk := func() []Track {
		return []Track{
			{ID: "a", Title: "Alpha", Artist: "A"},
			{ID: "b", Title: "Bravo", Artist: "B"},
			{ID: "c", Title: "Charlie", Artist: "C"},
			{ID: "d", Title: "Delta", Artist: "D"},
		}
	}
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano()
	stats := map[string]PlaySortStats{
		"a": {Plays: 1, LastPlayed: base},
		"b": {Plays: 4, LastPlayed: base + int64(time.Hour)},
		"d": {Plays: 2, LastPlayed: base + int64(2*time.Hour)},
	}
	order := func(tt []Track) string {
		var b strings.Builder
		for _, tr := range tt {
			b.WriteString(tr.ID)
		}
		return b.String()
	}
	asc := mk()
	SortTracksWithStats(asc, SortLastPlayed, stats, false)
	// d (2h) newest, b (1h), a (0), never-played c last.
	if got := order(asc); got != "dbac" {
		t.Fatalf("last_played asc=%s, want dbac", got)
	}
	desc := mk()
	SortTracksWithStats(desc, SortLastPlayed, stats, true)
	// Reversed: a oldest played first, then b, d; never-played c still last.
	if got := order(desc); got != "abdc" {
		t.Fatalf("last_played desc=%s, want abdc", got)
	}
	none := mk()
	SortTracksWithStats(none, SortLastPlayed, nil, false)
	if got := order(none); got != "abcd" {
		t.Fatalf("last_played nil=%s, want abcd", got)
	}
	// Ties fall back to artist/album ordering (b before d when equal times).
	ties := map[string]PlaySortStats{
		"a": {Plays: 1, LastPlayed: base},
		"b": {Plays: 1, LastPlayed: base},
		"c": {Plays: 1, LastPlayed: base},
		"d": {Plays: 1, LastPlayed: base},
	}
	tieOrd := mk()
	SortTracksWithStats(tieOrd, SortLastPlayed, ties, false)
	if got := order(tieOrd); got != "abcd" {
		t.Fatalf("last_played ties=%s, want abcd", got)
	}
}
