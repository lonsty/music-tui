package store

import (
	"fmt"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestParseListeningStatsTopLimit(t *testing.T) {
	cases := map[string]int{
		"":      ListeningStatsTopLimit,
		"5":     5,
		"10":    10,
		" 20 ":  20,
		"50":    50,
		"999":   MaxListeningStatsTopLimit,
		"0":     ListeningStatsTopLimit,
		"-3":    ListeningStatsTopLimit,
		"bogus": ListeningStatsTopLimit,
		"12x":   ListeningStatsTopLimit,
	}
	for raw, want := range cases {
		if got := ParseListeningStatsTopLimit(raw); got != want {
			t.Errorf("ParseListeningStatsTopLimit(%q) = %d, want %d", raw, got, want)
		}
	}
}

func TestAggregateListeningStatsTopLimit(t *testing.T) {
	now := time.Now().UTC()
	var tracks []library.Track
	var rows []PlayHistoryEntry
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("t%02d", i)
		tracks = append(tracks, library.Track{
			ID: id, Path: "/m/" + id + ".mp3", Title: id, Artist: fmt.Sprintf("Artist %02d", i),
			Album: fmt.Sprintf("Album %02d", i), Genre: fmt.Sprintf("Genre %02d", i),
		})
		rows = append(rows, PlayHistoryEntry{TrackID: id, PlayedAt: now.Add(-time.Duration(i) * time.Minute)})
	}
	def := AggregateListeningStatsWithPlaysTop(rows, tracks, "", 0, 0, nil)
	if len(def.TopTracks) != ListeningStatsTopLimit || len(def.TopArtists) != ListeningStatsTopLimit ||
		len(def.TopAlbums) != ListeningStatsTopLimit || len(def.TopGenres) != ListeningStatsTopLimit {
		t.Fatalf("default caps = %d/%d/%d/%d", len(def.TopTracks), len(def.TopArtists), len(def.TopAlbums), len(def.TopGenres))
	}
	big := AggregateListeningStatsWithPlaysTop(rows, tracks, "", 0, 10, nil)
	if len(big.TopTracks) != 10 || len(big.TopArtists) != 10 || len(big.TopAlbums) != 10 || len(big.TopGenres) != 10 {
		t.Fatalf("top 10 caps = %d/%d/%d/%d", len(big.TopTracks), len(big.TopArtists), len(big.TopAlbums), len(big.TopGenres))
	}
	clamped := AggregateListeningStatsWithPlaysTop(rows, tracks, "", 0, 999, nil)
	if len(clamped.TopTracks) != 12 {
		t.Fatalf("clamped caps = %d, want 12", len(clamped.TopTracks))
	}
}

func TestListeningStatsTopExports(t *testing.T) {
	now := time.Now().UTC()
	var tracks []library.Track
	var rows []PlayHistoryEntry
	for i := 0; i < 7; i++ {
		id := fmt.Sprintf("t%02d", i)
		tracks = append(tracks, library.Track{
			ID: id, Path: "/m/" + id + ".mp3", Title: id, Artist: fmt.Sprintf("Artist %02d", i),
			Album: fmt.Sprintf("Album %02d", i), Genre: fmt.Sprintf("Genre %02d", i),
		})
		rows = append(rows, PlayHistoryEntry{TrackID: id, PlayedAt: now.Add(-time.Duration(i) * time.Minute)})
	}
	for _, n := range []int{3, 6} {
		if got := len(ListeningStatsArtistTracksWithPlaysTop(rows, tracks, "", n, nil)); got != n {
			t.Errorf("artist export top %d = %d", n, got)
		}
		if got := len(ListeningStatsAlbumTracksWithPlaysTop(rows, tracks, "", n, nil)); got != n {
			t.Errorf("album export top %d = %d", n, got)
		}
		if got := len(ListeningStatsGenreTracksWithPlaysTop(rows, tracks, "", n, nil)); got != n {
			t.Errorf("genre export top %d = %d", n, got)
		}
	}
}
