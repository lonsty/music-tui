package tui

import (
	"fmt"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlayPlanTracks() []library.Track {
	return []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", AlbumArtist: "Miles Davis", Album: "Kind of Blue", Year: "1959", FileFormat: "FLAC", Rating: 5, Duration: 5*time.Minute + 30*time.Second},
		{ID: "t2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait", Year: "1956", FileFormat: "MP3", Rating: 3, Duration: 3 * time.Minute},
		{ID: "t3", Path: "/m/3.mp3", Title: "Autumn Leaves", Artist: "Cannonball", Album: "Somethin' Else", Year: "1958", FileFormat: "MP3", Rating: 0, Duration: 6 * time.Minute},
		{ID: "t4", Path: "/m/4.flac", Title: "Über Song – Ärtist", Artist: "Müller", Album: "Café", Year: "", FileFormat: "FLAC", Rating: 2, Duration: 2 * time.Minute},
		{ID: "t5", Path: "/m/5.mp3", Title: "", Artist: "Unknown Artist", Album: "", Year: "2001", FileFormat: "MP3", Rating: 4, Duration: 0},
	}
}

var overlayPlanQueries = []string{
	"blue", "BLUE moon", "miles", "t:leaves", "s:bill", "a:kind",
	"-live", "-t:blue", `a:"kind of blue"`, "flac", "f:mp3",
	"y:1958", "y:>=1958", "y:<1959", "y:1955..1958", "-y:1958",
	"r:5", "r:>=3", "r:1..4", "-r:5",
	"d:3:00", "d:>=5:00", "d:2:00..5:30", "-d:<3:00",
	"k:0", "k:>=1", "k:1..2",
	"über", "müller", "café", "song",
	"unknown", "t:", "a:", "zzz", "",
}

func TestOverlayPlanFiltersMatchLegacy(t *testing.T) {
	tracks := overlayPlanTracks()
	plays := map[string]library.PlaySortStats{
		"t1": {Plays: 3, LastPlayed: 100},
		"t2": {Plays: 1, LastPlayed: 50},
	}
	for _, q := range overlayPlanQueries {
		// Local library scan (already compiled) vs legacy per-track matcher.
		plan := compileTrackQuery(q)
		for i := range tracks {
			got := plan.MatchPlays(tracks[i], searchPlayCount(plays, tracks[i].ID))
			want := library.MatchTrackQueryPlays(tracks[i], q, searchPlayCount(plays, tracks[i].ID))
			if got != want {
				t.Errorf("plan mismatch query %q track %s: plan=%v legacy=%v", q, tracks[i].ID, got, want)
			}
		}
		// Queue filter (planned rebuild) vs legacy reference.
		a := testApp(tracks...)
		a.playCounts = plays
		a.ids = []string{"t1", "t2", "t3", "t4", "t5", "ghost"}
		a.qQuery = q
		a.rebuildQueueVisibleFilter()
		var gotIDs []string
		for pos := 0; pos < a.queueViewLen(); pos++ {
			gotIDs = append(gotIDs, a.queueIDAt(pos))
		}
		var wantIDs []string
		for _, id := range a.ids {
			if q == "" {
				wantIDs = append(wantIDs, id) // empty query keeps missing entries too
				continue
			}
			if pos := a.trackPos(id); pos >= 0 && library.MatchTrackQueryPlays(tracks[pos], q, searchPlayCount(plays, id)) {
				wantIDs = append(wantIDs, id)
			}
		}
		if fmt.Sprint(gotIDs) != fmt.Sprint(wantIDs) {
			t.Errorf("queue filter query %q = %v, want %v", q, gotIDs, wantIDs)
		}
		// Recent overlay filter.
		a.recentTracks = tracks
		a.rQuery = q
		a.rebuildRecentFiltered()
		gotRecent := make([]string, 0, a.recentViewLen())
		for pos := 0; pos < a.recentViewLen(); pos++ {
			gotRecent = append(gotRecent, a.recentTrackAt(pos).ID)
		}
		wantRecent := make([]string, 0, len(tracks))
		for i := range tracks {
			if library.MatchTrackQueryPlays(tracks[i], q, searchPlayCount(plays, tracks[i].ID)) {
				wantRecent = append(wantRecent, tracks[i].ID)
			}
		}
		if fmt.Sprint(gotRecent) != fmt.Sprint(wantRecent) {
			t.Errorf("recent filter query %q = %v, want %v", q, gotRecent, wantRecent)
		}
		// Top-played overlay filter.
		a.tpEntries = nil
		for i := range tracks {
			a.tpEntries = append(a.tpEntries, store.PlayStatEntry{
				Track:        tracks[i],
				PlayCount:    plays[tracks[i].ID].Plays,
				LastPlayedAt: time.Unix(0, plays[tracks[i].ID].LastPlayed),
			})
		}
		a.tpQuery = q
		a.rebuildTopPlayedFiltered()
		gotTP := make([]string, 0, a.topPlayedViewLen())
		for pos := 0; pos < a.topPlayedViewLen(); pos++ {
			gotTP = append(gotTP, a.topPlayedAt(pos).Track.ID)
		}
		var wantTP []string
		for i := range a.tpEntries {
			tr := a.tpEntries[i].Track
			if library.MatchTrackQueryPlays(tr, q, searchPlayCount(plays, tr.ID)) {
				wantTP = append(wantTP, tr.ID)
			}
		}
		if fmt.Sprint(gotTP) != fmt.Sprint(wantTP) {
			t.Errorf("top-played filter query %q = %v, want %v", q, gotTP, wantTP)
		}
	}
}

func TestDuplicatesPlanFilterMatchesLegacy(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)
	a := duplicatesSortApp(t)
	for _, q := range []string{"blue", "green", "-blue", "miles", "cannon", "zzz", ""} {
		a.dupQuery = q
		a.rebuildDuplicatesDisplay()
		got := a.duplicatesViewLen()
		want := 0
		for gidx := range a.dupGroups {
			hit := false
			for i := range a.dupGroups[gidx].Tracks {
				if library.MatchTrackQueryPlays(a.dupGroups[gidx].Tracks[i], q, 0) {
					hit = true
					break
				}
			}
			if hit {
				want++
			}
		}
		if got != want {
			t.Errorf("duplicates filter query %q len = %d, want %d", q, got, want)
		}
	}
}

func BenchmarkQueueFilter200(b *testing.B) {
	tracks := make([]library.Track, 200)
	for i := range tracks {
		tracks[i] = library.Track{
			ID:         fmt.Sprintf("id-%d", i),
			Path:       fmt.Sprintf("/m/%d.mp3", i),
			Title:      fmt.Sprintf("Track %d Blue", i),
			Artist:     fmt.Sprintf("Artist %d", i/10),
			Album:      fmt.Sprintf("Album %d", i/20),
			FileFormat: "MP3",
			Duration:   time.Duration(i+1) * time.Second,
			Rating:     i % 6,
		}
	}
	a := testApp(tracks...)
	a.ids = make([]string, len(tracks))
	for i := range tracks {
		a.ids[i] = tracks[i].ID
	}
	a.qQuery = "blue -r:0 a:album 1 d:>=5s"
	b.Run("Planned", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			a.rebuildQueueVisibleFilter()
		}
	})
	b.Run("LegacyPerTrack", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			for _, id := range a.ids {
				if pos := a.trackPos(id); pos >= 0 {
					_ = library.MatchTrackQueryPlays(a.tracks[pos], a.qQuery, 0)
				}
			}
		}
	})
}
