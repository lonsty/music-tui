package library

import (
	"strings"
	"testing"
	"time"
)

func sortOrderIDs(tracks []Track, order SortOrder) []string {
	cp := append([]Track(nil), tracks...)
	SortTracks(cp, order)
	ids := make([]string, len(cp))
	for i := range cp {
		ids[i] = cp[i].ID
	}
	return ids
}

func sortOrderFixture() []Track {
	return []Track{
		{ID: "c", Title: "Zebra", Artist: "Artist B", Album: "Alpha", Year: "2001", TrackNumber: "1", Duration: 3 * time.Minute, FileFormat: "MP3"},
		{ID: "a", Title: "apple", Artist: "Artist A", Album: "Beta", Year: "1999", TrackNumber: "2", Duration: 5 * time.Minute, FileFormat: "FLAC"},
		{ID: "b", Title: "Apple", Artist: "Artist A", Album: "Alpha", TrackNumber: "3", Duration: 2 * time.Minute, FileFormat: "WAV"},
		{ID: "d", Title: "banana", Artist: "Artist C", Album: "Gamma", Year: "2010", TrackNumber: "1", Duration: 4 * time.Minute, FileFormat: "OGG"},
	}
}

func assertOrder(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len %d, want %d", label, len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: got %v, want %v", label, got, want)
		}
	}
}

func TestSortOrderCycle(t *testing.T) {
	seen := map[SortOrder]bool{}
	o := SortArtistAlbum
	for i := 0; i < int(SortOrderCount); i++ {
		if seen[o] {
			t.Fatalf("cycle repeated %v early", o)
		}
		seen[o] = true
		o = NextSortOrder(o)
	}
	if o != SortArtistAlbum {
		t.Fatalf("cycle ended at %v, want SortArtistAlbum", o)
	}
	if NextSortOrder(SortOrder(-1)) != SortArtistAlbum || NextSortOrder(SortOrderCount) != SortArtistAlbum {
		t.Fatal("unknown values must wrap to default")
	}
}

func TestSortOrderKeyParse(t *testing.T) {
	for o := SortOrder(0); o < SortOrderCount; o++ {
		if got := ParseSortOrder(SortOrderKey(o)); got != o {
			t.Errorf("ParseSortOrder(SortOrderKey(%v)) = %v", o, got)
		}
	}
	if ParseSortOrder("") != SortArtistAlbum || ParseSortOrder("bogus") != SortArtistAlbum {
		t.Fatal("unknown strings must map to default")
	}
}

func TestSortTracksByTitle(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortTitle)
	// Title fold ties fall back to the default ordering.
	want := []string{"a", "b", "d", "c"}
	assertOrder(t, "title", got, want)
}

func TestSortTracksByAlbum(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortAlbum)
	want := []string{"b", "c", "a", "d"}
	assertOrder(t, "album", got, want)
}

func TestSortTracksByYearNewestFirst(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortYear)
	// 2010 (d), 2001 (c), 1999 (a), missing year (b) last.
	want := []string{"d", "c", "a", "b"}
	assertOrder(t, "year", got, want)
}

func TestSortTracksByDuration(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortDuration)
	want := []string{"b", "c", "d", "a"}
	assertOrder(t, "duration", got, want)
}

func TestSortTracksByFormatQuality(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortFormat)
	// FLAC (a) > WAV (b) > OGG (d) > MP3 (c).
	want := []string{"a", "b", "d", "c"}
	assertOrder(t, "format", got, want)
}

func TestSortTracksDefaultDelegates(t *testing.T) {
	got := sortOrderIDs(sortOrderFixture(), SortArtistAlbum)
	want := sortOrderIDs(sortOrderFixture(), SortArtistAlbum)
	assertOrder(t, "default", got, want)
	// Sorting does not mutate the fixture.
	if sortOrderFixture()[0].ID != "c" {
		t.Fatal("fixture mutated")
	}
}

func TestSortTracksByRecentlyAdded(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	tracks := []Track{
		{ID: "old", Title: "Old", Artist: "A", AddedAt: base},
		{ID: "none", Title: "None", Artist: "A"},
		{ID: "new", Title: "New", Artist: "A", AddedAt: base.Add(2 * time.Hour)},
		{ID: "mid", Title: "Mid", Artist: "A", AddedAt: base.Add(time.Hour)},
		{ID: "mid2", Title: "Mid2", Artist: "A", AddedAt: base.Add(time.Hour)},
	}
	got := sortOrderIDs(tracks, SortRecentlyAdded)
	// Newest first; equal timestamps keep the default title order (Mid, Mid2);
	// unknown added time sorts last.
	want := []string{"new", "mid", "mid2", "old", "none"}
	assertOrder(t, "recently added", got, want)
}

func TestSortGenreOrderAndMissingLast(t *testing.T) {
	if got := SortOrderKey(SortGenre); got != "genre" {
		t.Fatalf("SortOrderKey(SortGenre) = %q, want genre", got)
	}
	if got := ParseSortOrder("genre"); got != SortGenre {
		t.Fatalf("ParseSortOrder(genre) = %v", got)
	}
	if NextSortOrder(SortGenre) != SortPlayCount {
		t.Fatalf("NextSortOrder(SortGenre) = %v, want SortPlayCount", NextSortOrder(SortGenre))
	}
	if NextSortOrder(SortPlayCount) != SortRating {
		t.Fatalf("NextSortOrder(SortPlayCount) = %v, want SortRating", NextSortOrder(SortPlayCount))
	}
	if NextSortOrder(SortRating) != SortLastPlayed {
		t.Fatalf("NextSortOrder(SortRating) = %v, want SortLastPlayed", NextSortOrder(SortRating))
	}
	if NextSortOrder(SortLastPlayed) != SortArtistAlbum {
		t.Fatalf("NextSortOrder(SortLastPlayed) = %v, want SortArtistAlbum", NextSortOrder(SortLastPlayed))
	}
	tracks := []Track{
		{ID: "a", Title: "Alpha", Artist: "A", Genre: "rock"},
		{ID: "b", Title: "Beta", Artist: "B", Genre: ""},
		{ID: "c", Title: "Gamma", Artist: "C", Genre: "Jazz"},
		{ID: "d", Title: "Delta", Artist: "D", Genre: "  JAZZ "},
		{ID: "e", Title: "Echo", Artist: "E", Genre: "  "},
		{ID: "f", Title: "Foxtrot", Artist: "F", Genre: "Ambient"},
	}
	SortTracks(tracks, SortGenre)
	got := ""
	for _, tr := range tracks {
		got += tr.ID
	}
	// Ambient, Jazz (c before d by title), rock, then missing/blank last in
	// default artist/album order (B then E).
	if got != "fcdabe" {
		t.Fatalf("genre order = %q, want fcdabe", got)
	}
}

func TestSortTracksDesc(t *testing.T) {
	mk := func() []Track {
		return []Track{
			{ID: "a", Title: "Alpha", Artist: "A", Album: "One", Year: "2001", Genre: "Rock", FileFormat: "MP3", Duration: 3 * time.Second, AddedAt: time.Unix(100, 0)},
			{ID: "b", Title: "Bravo", Artist: "B", Album: "Two", Year: "2005", Genre: "Jazz", FileFormat: "FLAC", Duration: 1 * time.Second, AddedAt: time.Unix(300, 0)},
			{ID: "c", Title: "Charlie", Artist: "C", Album: "Three", Year: "", Genre: "", FileFormat: "WAV", Duration: 2 * time.Second},
		}
	}
	order := func(tt []Track) string {
		var b strings.Builder
		for _, tr := range tt {
			b.WriteString(tr.ID)
		}
		return b.String()
	}
	asc := mk()
	SortTracks(asc, SortTitle)
	desc := mk()
	SortTracksDesc(desc, SortTitle)
	if order(asc) != "abc" || order(desc) != "cba" {
		t.Fatalf("title asc=%s desc=%s", order(asc), order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortYear)
	// Missing year stays last; real years ascending.
	if order(desc) != "abc" {
		t.Fatalf("year desc=%s", order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortDuration)
	if order(desc) != "acb" {
		t.Fatalf("duration desc=%s", order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortGenre)
	if order(desc) != "abc" {
		t.Fatalf("genre desc=%s", order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortRecentlyAdded)
	if order(desc) != "abc" {
		t.Fatalf("added desc=%s", order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortFormat)
	if order(desc) != "acb" {
		t.Fatalf("format desc=%s", order(desc))
	}
	desc = mk()
	SortTracksDesc(desc, SortArtistAlbum)
	if order(desc) != "cba" {
		t.Fatalf("artist_album desc=%s", order(desc))
	}
}

func TestSortByPlayCount(t *testing.T) {
	if got := SortOrderKey(SortPlayCount); got != "plays" {
		t.Fatalf("SortOrderKey(SortPlayCount) = %q, want plays", got)
	}
	if got := ParseSortOrder("plays"); got != SortPlayCount {
		t.Fatalf("ParseSortOrder(plays) = %v", got)
	}
	mk := func() []Track {
		return []Track{
			{ID: "a", Title: "Alpha", Artist: "A"},
			{ID: "b", Title: "Bravo", Artist: "B"},
			{ID: "c", Title: "Charlie", Artist: "C"},
			{ID: "d", Title: "Delta", Artist: "D"},
		}
	}
	plays := map[string]int{"a": 5, "b": 2, "d": 2}
	order := func(tt []Track) string {
		var b strings.Builder
		for _, tr := range tt {
			b.WriteString(tr.ID)
		}
		return b.String()
	}
	asc := mk()
	SortTracksWithPlays(asc, SortPlayCount, plays)
	// a(5), then b and d tie at 2 in default artist order (b before d), then
	// unplayed c last.
	if got := order(asc); got != "abdc" {
		t.Fatalf("plays asc=%s, want abdc", got)
	}
	desc := mk()
	SortTracksWithPlaysDesc(desc, SortPlayCount, plays)
	// Reversed primary key among played tracks (b/d tie -> b then d), unplayed c
	// still last.
	if got := order(desc); got != "bdac" {
		t.Fatalf("plays desc=%s, want bdac", got)
	}
	// Nil or empty plays map falls back to the default artist/album order.
	none := mk()
	SortTracksWithPlays(none, SortPlayCount, nil)
	if got := order(none); got != "abcd" {
		t.Fatalf("plays nil=%s, want abcd", got)
	}
	// Plain SortTracks on SortPlayCount treats every track as unplayed.
	plain := mk()
	SortTracks(plain, SortPlayCount)
	if got := order(plain); got != "abcd" {
		t.Fatalf("plain plays sort=%s, want abcd", got)
	}
}

func TestSortRatingOrderAndUnratedLast(t *testing.T) {
	if SortOrderKey(SortRating) != "rating" {
		t.Fatalf("SortOrderKey(SortRating) = %q, want rating", SortOrderKey(SortRating))
	}
	if ParseSortOrder("rating") != SortRating {
		t.Fatalf("ParseSortOrder(rating) = %v", ParseSortOrder("rating"))
	}
	base := []Track{
		{ID: "u", Title: "Echo", Artist: "E", Rating: 0},
		{ID: "r2", Title: "Beta", Artist: "B", Rating: 2},
		{ID: "r5", Title: "Alpha", Artist: "A", Rating: 5},
		{ID: "r2b", Title: "Delta", Artist: "D", Rating: 2},
	}
	idsOf := func(ts []Track) []string {
		out := make([]string, len(ts))
		for i := range ts {
			out[i] = ts[i].ID
		}
		return out
	}
	tracks := append([]Track(nil), base...)
	SortTracks(tracks, SortRating)
	assertOrder(t, "rating desc", idsOf(tracks), []string{"r5", "r2", "r2b", "u"})
	tracks = append([]Track(nil), base...)
	SortTracksDesc(tracks, SortRating)
	assertOrder(t, "rating asc", idsOf(tracks), []string{"r2", "r2b", "r5", "u"})
}
