package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func recentSortTestApp() *App {
	a := testApp(
		library.Track{ID: "r1", Path: "/m/1.mp3", Title: "Zebra", Artist: "B", Album: "Beta", Year: "2001", FileFormat: "MP3", Duration: 5 * time.Minute, Genre: ""},
		library.Track{ID: "r2", Path: "/m/2.mp3", Title: "apple", Artist: "A", Album: "Gamma", Year: "1999", FileFormat: "FLAC", Duration: 2 * time.Minute, Genre: "rock"},
		library.Track{ID: "r3", Path: "/m/3.mp3", Title: "Album", Artist: "C", Album: "Alpha", Year: "2005", FileFormat: "WAV", Duration: 3 * time.Minute, Genre: "Jazz"},
	)
	a.W, a.H = 100, 30
	a.activeOvl = overlayRecent
	now := time.Now()
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.recentTimes = []time.Time{now, now.Add(-time.Hour), now.Add(-2 * time.Hour)}
	a.recentLoaded = true
	a.recentCursor = 1 // r2 apple
	return a
}

func recentSortIDs(a *App) string {
	ids := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		ids[i] = a.recentTracks[i].ID
	}
	return strings.Join(ids, ",")
}

func TestRecentSortCyclesAndKeepsCursor(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortTitle {
		t.Fatalf("recentSort = %v, want title", a.recentSort)
	}
	// Title: Album (r3), apple (r2), Zebra (r1).
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("title sorted = %s", got)
	}
	if got, ok := a.recentTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if !strings.Contains(a.statusMsg, "Title") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Times stay aligned with tracks.
	if len(a.recentTimes) != 3 || a.recentTimes[1].IsZero() {
		t.Fatalf("times not aligned: %v", a.recentTimes)
	}
	// Artist: A (r2), B (r1), C (r3).
	a.handleRecentKey(runeMsg("o"))
	if got := recentSortIDs(a); got != "r2,r1,r3" {
		t.Fatalf("artist sorted = %s", got)
	}
	// Duration: r2 2m, r3 3m, r1 5m.
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortAlbum {
		t.Fatalf("recentSort = %v, want album", a.recentSort)
	}
}

// recentSortAllFieldsApp uses a dedicated fixture whose secondary fields
// produce distinct orders for every sort field, including an empty year so
// the empty-last rule is exercised.
func recentSortAllFieldsApp() *App {
	a := testApp(
		library.Track{ID: "r1", Path: "/m/1.mp3", Title: "Zebra", Artist: "B", Album: "Beta", Year: "", FileFormat: "MP3", Duration: 5 * time.Minute, Genre: "", Rating: 0},
		library.Track{ID: "r2", Path: "/m/2.mp3", Title: "apple", Artist: "A", Album: "Gamma", Year: "1999", FileFormat: "FLAC", Duration: 2 * time.Minute, Genre: "rock", Rating: 2},
		library.Track{ID: "r3", Path: "/m/3.mp3", Title: "Album", Artist: "C", Album: "Alpha", Year: "2005", FileFormat: "WAV", Duration: 3 * time.Minute, Genre: "Jazz", Rating: 5},
	)
	a.W, a.H = 100, 30
	a.activeOvl = overlayRecent
	now := time.Now()
	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.recentTimes = []time.Time{now, now.Add(-time.Hour), now.Add(-2 * time.Hour)}
	a.recentLoaded = true
	a.recentCursor = 0
	return a
}

func TestRecentSortAllFields(t *testing.T) {
	a := recentSortAllFieldsApp()
	// Cycle order: title, artist, album, format, year, duration, back to recent.
	steps := []struct {
		order recentSortOrder
		want  string
		label string
	}{
		{recentSortTitle, "r3,r2,r1", "Title"},
		{recentSortArtist, "r2,r1,r3", "Artist"},
		{recentSortAlbum, "r3,r1,r2", "Album"},
		// Format quality order checked against the shared comparator below.
		{recentSortFormat, "", "Format quality"},
		// Year ascending, empty last: 1999(r2), 2005(r3), ""(r1).
		{recentSortYear, "r2,r3,r1", "Year (newest)"},
		// Duration ascending: 2m(r2), 3m(r3), 5m(r1).
		{recentSortDuration, "r2,r3,r1", "Duration (shortest)"},
		// Genre ascending, missing last: Jazz(r3), rock(r2), ""(r1).
		{recentSortGenre, "r3,r2,r1", "Genre"},
		// Rating descending, unrated last: r3(5), r2(2), r1(0).
		{recentSortRating, "r3,r2,r1", "Rating"},
		// Back to default: newest first r1, r2, r3.
		{recentSortRecent, "r1,r2,r3", "Recent"},
	}
	for i, st := range steps {
		a.handleRecentKey(runeMsg("o"))
		if a.recentSort != st.order {
			t.Fatalf("step %d: recentSort = %v, want %v", i, a.recentSort, st.order)
		}
		if st.want != "" {
			if got := recentSortIDs(a); got != st.want {
				t.Fatalf("step %d (%v): order = %s, want %s", i, st.order, got, st.want)
			}
		}
		if !strings.Contains(a.statusMsg, st.label) {
			t.Fatalf("step %d: status = %q, want label %q", i, a.statusMsg, st.label)
		}
	}
	// Times stay aligned with the restored default order after the full cycle.
	if !a.recentTimes[0].After(a.recentTimes[1]) || !a.recentTimes[1].After(a.recentTimes[2]) {
		t.Fatalf("times not restored newest-first: %v", a.recentTimes)
	}
	// Format sort matches the shared format comparator.
	byFormat := []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	slices.SortStableFunc(byFormat, sortFormatCmp)
	want := make([]string, len(byFormat))
	for i := range byFormat {
		want[i] = byFormat[i].ID
	}
	b := recentSortAllFieldsApp()
	b.recentSort = recentSortAlbum // one step before format
	b.handleRecentKey(runeMsg("o"))
	if strings.Join(want, ",") != recentSortIDs(b) {
		t.Fatalf("format order = %s, comparator order = %s", recentSortIDs(b), strings.Join(want, ","))
	}
}

func TestTopPlayedSortAllFields(t *testing.T) {
	a := topPlayedSortTestApp()
	// Fixture: r3=9 plays, r1=5, r2=3.  Title: r3,r2,r1.
	steps := []struct {
		order topPlayedSortOrder
		want  string
		label string
	}{
		{topPlayedSortTitle, "r3,r2,r1", "Title"},
		{topPlayedSortArtist, "r2,r1,r3", "Artist"},
		// Albums: Alpha(r3), Beta(r1), Gamma(r2).
		{topPlayedSortAlbum, "r3,r1,r2", "Album"},
		// Format quality checked against the shared comparator below.
		{topPlayedSortFormat, "", "Format quality"},
		// Years: 1999(r2), 2001(r1), 2005(r3).
		{topPlayedSortYear, "r2,r1,r3", "Year (newest)"},
		// Durations: 2m(r2), 3m(r3), 5m(r1).
		{topPlayedSortDuration, "r2,r3,r1", "Duration (shortest)"},
		// Genre ascending, missing last: Jazz(r3), rock(r2), ""(r1).
		{topPlayedSortGenre, "r3,r2,r1", "Genre"},
		// Rating descending, unrated last: r3(5), r2(2), r1(0).
		{topPlayedSortRating, "r3,r2,r1", "Rating"},
		// Back to play count desc: r3(9), r1(5), r2(3).
		{topPlayedSortCount, "r3,r1,r2", "Play count"},
	}
	for i, st := range steps {
		a.handleTopPlayedKey(runeMsg("o"))
		if a.tpSort != st.order {
			t.Fatalf("step %d: tpSort = %v, want %v", i, a.tpSort, st.order)
		}
		if st.want != "" {
			if got := tpIDs(a); got != st.want {
				t.Fatalf("step %d (%v): order = %s, want %s", i, st.order, got, st.want)
			}
		}
		if !strings.Contains(a.statusMsg, st.label) {
			t.Fatalf("step %d: status = %q, want label %q", i, a.statusMsg, st.label)
		}
	}
	// The format step order equals the shared comparator.
	byFormat := []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	slices.SortStableFunc(byFormat, sortFormatCmp)
	b := topPlayedSortTestApp()
	b.tpSort = topPlayedSortAlbum // one step before format
	b.handleTopPlayedKey(runeMsg("o"))
	var got []string
	for i := range byFormat {
		got = append(got, byFormat[i].ID)
	}
	if strings.Join(got, ",") != tpIDs(b) {
		t.Fatalf("format order = %s, comparator = %s", tpIDs(b), strings.Join(got, ","))
	}
}

func TestTopPlayedSortDefaultRestoresCountThenLastPlayed(t *testing.T) {
	a := topPlayedSortTestApp()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Equal play counts break ties by most recent last-played time; equal
	// both keep original order.
	a.tpEntries = []store.PlayStatEntry{
		{Track: library.Track{ID: "x", Title: "Zed", Artist: "A"}, PlayCount: 2, LastPlayedAt: base},
		{Track: library.Track{ID: "y", Title: "Yak", Artist: "B"}, PlayCount: 2, LastPlayedAt: base.Add(time.Hour)},
		{Track: library.Track{ID: "z", Title: "Xen", Artist: "C"}, PlayCount: 5, LastPlayedAt: base},
	}
	a.tpSort = topPlayedSortTitle
	a.applyTopPlayedSort(topPlayedSortCount)
	// Expected: z (5), y (2, newer), x (2, older).
	if got := tpIDs(a); got != "z,y,x" {
		t.Fatalf("default restore order = %s, want z,y,x", got)
	}
}

func TestRecentSortStableForEqualKeys(t *testing.T) {
	a := recentSortTestApp()
	a.recentTracks = []library.Track{
		{ID: "x", Title: "Same", Artist: "A"},
		{ID: "y", Title: "Same", Artist: "B"},
		{ID: "z", Title: "Same", Artist: "C"},
	}
	a.recentTimes = make([]time.Time, 3)
	a.recentSort = recentSortTitle
	a.applyRecentSort(recentSortTitle)
	if got := recentSortIDs(a); got != "x,y,z" {
		t.Fatalf("stable order = %s, want x,y,z", got)
	}
}

func TestRecentSortUnderFilter(t *testing.T) {
	a := recentSortTestApp()
	a.rQuery = "a"
	a.refreshRecentFilter()
	// "a" matches Zebra? no. Matches apple, Album (titles and artists A/C... artists B/A/C; default search matches title/artist/album).
	before := a.recentViewLen()
	if before == 0 {
		t.Fatal("filter matched nothing")
	}
	cur, ok := a.recentTrackAtCursor()
	if !ok {
		t.Fatal("no cursor track")
	}
	a.handleRecentKey(runeMsg("o"))
	if a.rQuery != "a" || a.rFiltered == nil {
		t.Fatal("filter cleared by sort")
	}
	afterCur, ok := a.recentTrackAtCursor()
	if !ok || afterCur.ID != cur.ID {
		t.Fatalf("cursor moved: %q -> %q", cur.ID, afterCur.ID)
	}
}

func TestRecentSortEmptyNoop(t *testing.T) {
	a := recentSortTestApp()
	a.recentTracks = nil
	a.recentTimes = nil
	a.statusMsg = ""
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortRecent || a.statusMsg != "" {
		t.Fatalf("empty sort changed state: sort=%v status=%q", a.recentSort, a.statusMsg)
	}
}

func TestRecentSortPersistsAcrossClose(t *testing.T) {
	a := recentSortTestApp()
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortTitle {
		t.Fatal("sort did not advance")
	}
	a.handleRecentKey(runeMsg("esc"))
	if a.recentSort != recentSortTitle {
		t.Fatalf("sort after close = %v, want persisted title", a.recentSort)
	}
	// Title order (Album, apple, Zebra -> r3, r2, r1) stays after close.
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("order after close = %s, want r3,r2,r1", got)
	}
}

func topPlayedSortTestApp() *App {
	a := recentSortTestApp()
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base.Add(time.Hour)},
		{Track: a.tracks[2], PlayCount: 9, LastPlayedAt: base.Add(2 * time.Hour)},
	}
	a.tpLoaded = true
	a.tpCursor = 1
	return a
}

func tpIDs(a *App) string {
	ids := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		ids[i] = a.tpEntries[i].Track.ID
	}
	return strings.Join(ids, ",")
}

func TestTopPlayedSortCyclesAndRestoresDefault(t *testing.T) {
	a := topPlayedSortTestApp()
	if got := tpIDs(a); got != "r1,r2,r3" {
		t.Fatalf("setup order = %s", got)
	}
	a.handleTopPlayedKey(runeMsg("o")) // title: Album (r3), apple (r2), Zebra (r1)
	if a.tpSort != topPlayedSortTitle {
		t.Fatalf("tpSort = %v, want title", a.tpSort)
	}
	if got := tpIDs(a); got != "r3,r2,r1" {
		t.Fatalf("title sorted = %s", got)
	}
	if got, ok := a.topPlayedTrackAtCursor(); !ok || got.ID != "r2" {
		t.Fatalf("cursor = %q ok=%v, want r2", got.ID, ok)
	}
	if a.tpEntries[0].PlayCount != 9 {
		t.Fatalf("play counts changed by sort: %+v", a.tpEntries[0])
	}
	// Close keeps the persisted sort preference (title); the data order stays
	// title-sorted, and cycling back to the default restores play-count order.
	a.handleTopPlayedKey(runeMsg("esc"))
	if a.tpSort != topPlayedSortTitle {
		t.Fatalf("tpSort after close = %v, want title", a.tpSort)
	}
	if got := tpIDs(a); got != "r3,r2,r1" {
		t.Fatalf("order after close = %s, want r3,r2,r1", got)
	}
}

func TestTopPlayedSortTiesKeepCountOrder(t *testing.T) {
	a := topPlayedSortTestApp()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: library.Track{ID: "x", Title: "Same", Artist: "A"}, PlayCount: 2, LastPlayedAt: base},
		{Track: library.Track{ID: "y", Title: "Same", Artist: "B"}, PlayCount: 7, LastPlayedAt: base},
	}
	a.tpSort = topPlayedSortTitle
	a.applyTopPlayedSort(topPlayedSortTitle)
	if got := tpIDs(a); got != "x,y" {
		t.Fatalf("tie order = %s, want x,y (stable)", got)
	}
}

func TestTopPlayedSortUnderFilterAndEmpty(t *testing.T) {
	a := topPlayedSortTestApp()
	a.tpQuery = "apple"
	a.refreshTopPlayedFilter()
	if a.topPlayedViewLen() != 1 {
		t.Fatalf("filtered view = %d, want 1", a.topPlayedViewLen())
	}
	a.handleTopPlayedKey(runeMsg("o"))
	if a.tpQuery != "apple" || a.topPlayedIndexOf(0) < 0 || a.tpEntries[a.topPlayedIndexOf(0)].Track.ID != "r2" {
		t.Fatalf("filter/selection broken after sort: query=%q", a.tpQuery)
	}
	b := topPlayedSortTestApp()
	b.tpEntries = nil
	b.statusMsg = ""
	b.handleTopPlayedKey(runeMsg("o"))
	if b.tpSort != topPlayedSortCount || b.statusMsg != "" {
		t.Fatalf("empty sort changed state: %v %q", b.tpSort, b.statusMsg)
	}
}

func TestOverlaySortKeymapAndReadme(t *testing.T) {
	a := recentSortTestApp()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("o"), a); !ok || got != actionReplaySort {
		t.Fatalf("o in recent overlay = %q, want replay.sort", got)
	}
	b := topPlayedSortTestApp()
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("o"), b); !ok || got != actionTopPlayedSort {
		t.Fatalf("o in top played overlay = %q, want top_played.sort", got)
	}
	table := ReadmeKeyTables()
	if !strings.Contains(table, "Sort recent history") || !strings.Contains(table, "Sort top played") {
		t.Fatal("README key tables missing overlay sort entries")
	}
}

func TestRecentSortDefaultPutsUnknownTimesLast(t *testing.T) {
	a := recentSortAllFieldsApp()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.recentTracks = []library.Track{
		{ID: "old", Title: "Old"},
		{ID: "zero", Title: "Zero"},
		{ID: "new", Title: "New"},
	}
	a.recentTimes = []time.Time{base, time.Time{}, base.Add(time.Hour)}
	a.recentSort = recentSortTitle
	a.applyRecentSort(recentSortRecent)
	if got := recentSortIDs(a); got != "new,old,zero" {
		t.Fatalf("default order = %s, want new,old,zero", got)
	}
}

func TestRecentSortRatingDescKeepsUnratedLast(t *testing.T) {
	a := recentSortAllFieldsApp()
	a.recentSort = recentSortGenre // one step before rating
	a.handleRecentKey(runeMsg("o"))
	if a.recentSort != recentSortRating {
		t.Fatalf("recentSort = %v, want recentSortRating", a.recentSort)
	}
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("rating order = %s, want r3,r2,r1", got)
	}
	a.handleRecentKey(runeMsg("O"))
	if got := recentSortIDs(a); got != "r2,r3,r1" {
		t.Fatalf("rating desc order = %s, want r2,r3,r1 (unrated last)", got)
	}
	// The times slice follows the tracks through the rated-only reversal.
	var r3Time, r2Time time.Time
	for i, tr := range a.recentTracks {
		switch tr.ID {
		case "r3":
			r3Time = a.recentTimes[i]
		case "r2":
			r2Time = a.recentTimes[i]
		}
	}
	if !r3Time.Before(r2Time) {
		t.Fatalf("times not aligned after desc: r3=%v r2=%v", r3Time, r2Time)
	}
	// Undo restores the pre-desc order.
	a.handleRecentKey(runeMsg("u"))
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("after undo = %s, want r3,r2,r1", got)
	}
}

func TestTopPlayedSortRatingDescKeepsUnratedLast(t *testing.T) {
	// recentSortAllFieldsApp carries the distinct ratings (r3=5, r2=2, r1=0).
	a := recentSortAllFieldsApp()
	a.activeOvl = overlayTopPlayed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5, LastPlayedAt: base},
		{Track: a.tracks[1], PlayCount: 3, LastPlayedAt: base.Add(time.Hour)},
		{Track: a.tracks[2], PlayCount: 9, LastPlayedAt: base.Add(2 * time.Hour)},
	}
	a.tpLoaded = true
	a.tpCursor = 0
	a.tpSort = topPlayedSortGenre // one step before rating
	a.handleTopPlayedKey(runeMsg("o"))
	if a.tpSort != topPlayedSortRating {
		t.Fatalf("tpSort = %v, want topPlayedSortRating", a.tpSort)
	}
	if got := tpIDs(a); got != "r3,r2,r1" {
		t.Fatalf("rating order = %s, want r3,r2,r1", got)
	}
	a.handleTopPlayedKey(runeMsg("O"))
	if got := tpIDs(a); got != "r2,r3,r1" {
		t.Fatalf("rating desc order = %s, want r2,r3,r1 (unrated last)", got)
	}
	if a.tpEntries[0].PlayCount != 3 || a.tpEntries[1].PlayCount != 9 || a.tpEntries[2].PlayCount != 5 {
		t.Fatalf("play stats not aligned: %+v", a.tpEntries)
	}
	// Closing keeps the rating sort preference (persisted view preference).
	a.closeOverlay()
	if a.tpSort != topPlayedSortRating || !a.tpSortDesc {
		t.Fatalf("close changed sort = %v desc=%v", a.tpSort, a.tpSortDesc)
	}
}
