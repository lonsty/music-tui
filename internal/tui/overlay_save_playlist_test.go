package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func overlaySaveTestStore(t *testing.T) *store.Store {
	t.Helper()
	st := openActionTestStore(t)
	for _, tr := range []library.Track{
		{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", Album: "Al", FileFormat: "FLAC"},
		{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", Album: "Al", FileFormat: "MP3"},
		{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C", Album: "Al2", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func savedPlaylistIDs(t *testing.T, st *store.Store, name string) []string {
	t.Helper()
	pl, err := st.GetPlaylistByName(name)
	if err != nil {
		t.Fatalf("playlist %q: %v", name, err)
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return ids
}

func TestOverlaySavePlaylistKeymap(t *testing.T) {
	a := testApp()
	cases := []struct {
		scope Scope
		want  ActionID
	}{
		{scopeOverlayRecent, actionReplaySavePlaylist},
		{scopeOverlayTopPlayed, actionTopPlayedSavePlaylist},
		{scopeOverlayDuplicates, actionDuplicatesSavePlaylist},
		{scopeOverlayListeningStats, actionListeningStatsSavePlaylist},
		{scopeOverlayQueue, actionQueueSavePlaylist},
	}
	for _, tc := range cases {
		got, ok := registry.Resolve([]Scope{tc.scope, scopeGlobal}, runeMsg("s"), a)
		if !ok || got != tc.want {
			t.Errorf("scope %s: s resolved to %q (ok=%v), want %s", tc.scope, got, ok, tc.want)
		}
	}
	if err := ValidateKeyRegistry(); err != nil {
		t.Fatalf("registry validation: %v", err)
	}
}

func TestRecentOverlaySavePlaylistRespectsFilter(t *testing.T) {
	st := overlaySaveTestStore(t)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", FileFormat: "FLAC"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
	)
	a.st = st
	a.W, a.H = 100, 30
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[2], a.tracks[0], a.tracks[1]}
	a.recentTimes = []time.Time{time.Now(), time.Now().Add(-time.Hour), time.Now().Add(-2 * time.Hour)}
	a.recentLoaded = true
	a.rQuery = "t:t"
	a.refreshRecentFilter()
	if a.recentViewLen() != 2 {
		t.Fatalf("filtered recent view = %d, want 2", a.recentViewLen())
	}
	cmd := a.handleRecentKey(runeMsg("s"))
	if cmd == nil {
		t.Fatal("s in recent overlay returned nil")
	}
	msg := cmd().(queueSavedMsg)
	if msg.err != nil || msg.count != 2 || msg.name != T("recent_title") {
		t.Fatalf("msg = %+v", msg)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "Saved 2 tracks to "+T("recent_title")) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if got := savedPlaylistIDs(t, st, T("recent_title")); strings.Join(got, ",") != "t3,t2" {
		t.Fatalf("saved recent order = %v, want [t3 t2]", got)
	}
	// Filter and overlay stay active; saving again suffixes the name.
	if a.rQuery != "t:t" || a.activeOvl != overlayRecent {
		t.Fatalf("overlay state changed: q=%q ovl=%v", a.rQuery, a.activeOvl)
	}
	msg = a.handleRecentKey(runeMsg("s"))().(queueSavedMsg)
	if msg.err != nil || msg.name != T("recent_title")+" (2)" {
		t.Fatalf("second save = %+v", msg)
	}
}

func TestRecentOverlaySavePlaylistEmptyNoop(t *testing.T) {
	st := overlaySaveTestStore(t)
	a := testApp(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	a.st = st
	a.activeOvl = overlayRecent
	a.recentTracks = nil
	a.recentTimes = nil
	a.recentLoaded = true
	if cmd := a.handleRecentKey(runeMsg("s")); cmd != nil {
		t.Fatal("empty recent save returned a command")
	}
	if a.statusMsg != T("recent_empty") {
		t.Fatalf("status = %q, want %q", a.statusMsg, T("recent_empty"))
	}
	if _, err := st.GetPlaylistByName(T("recent_title")); err == nil {
		t.Fatal("empty save created a playlist")
	}
}

func TestTopPlayedOverlaySavePlaylistRespectsWindowAndSort(t *testing.T) {
	st := overlaySaveTestStore(t)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B"},
		library.Track{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C"},
	)
	a.st = st
	now := time.Now()
	a.activeOvl = overlayTopPlayed
	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 1, LastPlayedAt: now.AddDate(0, 0, -30)},
		{Track: a.tracks[1], PlayCount: 5, LastPlayedAt: now.Add(-time.Hour)},
		{Track: a.tracks[2], PlayCount: 3, LastPlayedAt: now.Add(-2 * time.Hour)},
	}
	a.tpLoaded = true
	a.tpDays = 7
	a.recomputeTopPlayedWindow()
	if a.topPlayedViewLen() != 2 {
		t.Fatalf("windowed top played = %d, want 2", a.topPlayedViewLen())
	}
	// Reverse sort puts Three before Two.
	a.tpSortDesc = true
	a.applyTopPlayedSortDefault()
	cmd := a.handleTopPlayedKey(runeMsg("s"))
	if cmd == nil {
		t.Fatal("s in top played returned nil")
	}
	msg := cmd().(queueSavedMsg)
	if msg.err != nil || msg.count != 2 || msg.name != T("top_played_title") {
		t.Fatalf("msg = %+v", msg)
	}
	if got := savedPlaylistIDs(t, st, T("top_played_title")); strings.Join(got, ",") != "t3,t2" {
		t.Fatalf("saved top played order = %v, want [t3 t2]", got)
	}
	// Empty state creates nothing.
	b := testApp(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	b.st = overlaySaveTestStore(t)
	b.activeOvl = overlayTopPlayed
	if cmd := b.handleTopPlayedKey(runeMsg("s")); cmd != nil || b.statusMsg != T("top_played_empty") {
		t.Fatalf("empty top played cmd=%v status=%q", cmd, b.statusMsg)
	}
}

func TestDuplicatesOverlaySavePlaylistSavesBestMembers(t *testing.T) {
	st := overlaySaveTestStore(t)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.flac", Title: "One", Artist: "A", FileFormat: "FLAC"},
		library.Track{ID: "t1b", Path: "/m/t1b.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", FileFormat: "FLAC"},
		library.Track{ID: "t2b", Path: "/m/t2b.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
	)
	a.st = st
	a.activeOvl = overlayDuplicates
	a.dupGroups = library.DuplicateGroups(a.tracks)
	if len(a.dupGroups) != 2 {
		t.Fatalf("dup groups = %d, want 2", len(a.dupGroups))
	}
	a.dupLoaded = true
	cmd := a.handleDuplicatesKey(runeMsg("s"))
	if cmd == nil {
		t.Fatal("s in duplicates returned nil")
	}
	msg := cmd().(queueSavedMsg)
	if msg.err != nil || msg.count != 2 || msg.name != T("duplicates_title") {
		t.Fatalf("msg = %+v", msg)
	}
	if got := savedPlaylistIDs(t, st, T("duplicates_title")); strings.Join(got, ",") != "t1,t2" {
		t.Fatalf("saved duplicates = %v, want [t1 t2]", got)
	}
	b := testApp(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	b.st = overlaySaveTestStore(t)
	b.activeOvl = overlayDuplicates
	b.dupGroups = nil
	if cmd := b.handleDuplicatesKey(runeMsg("s")); cmd != nil || b.statusMsg != T("duplicates_empty") {
		t.Fatalf("empty duplicates cmd=%v status=%q", cmd, b.statusMsg)
	}
}

func TestListeningStatsOverlaySavePlaylist(t *testing.T) {
	st := overlaySaveTestStore(t)
	now := time.Now()
	for _, call := range []struct {
		id string
		at time.Time
	}{
		{"t1", now.Add(-48 * time.Hour)},
		{"t2", now.Add(-time.Hour)},
		{"t2", now.Add(-2 * time.Hour)},
		{"t3", now.Add(-3 * time.Hour)},
		{"t3", now.Add(-4 * time.Hour)},
		{"t3", now.Add(-5 * time.Hour)},
	} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B"},
		library.Track{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C"},
	)
	a.st = st
	a.activeOvl = overlayListeningStats
	rows, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	a.lsRows = rows
	a.lsTracks = append([]library.Track(nil), a.tracks...)
	a.lsLoaded = true
	a.lsQuery = "t:t"
	a.recomputeListeningStats()
	cmd := a.handleListeningStatsKey(runeMsg("s"))
	if cmd == nil {
		t.Fatal("s in listening stats returned nil")
	}
	msg := cmd().(queueSavedMsg)
	if msg.err != nil || msg.count != 2 || msg.name != T("listening_title") {
		t.Fatalf("msg = %+v", msg)
	}
	if got := savedPlaylistIDs(t, st, T("listening_title")); strings.Join(got, ",") != "t3,t2" {
		t.Fatalf("saved listening tracks = %v, want [t3 t2]", got)
	}
	// Empty filtered view creates nothing.
	b := testApp(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	b.st = overlaySaveTestStore(t)
	b.activeOvl = overlayListeningStats
	b.lsRows = rows
	b.lsTracks = append([]library.Track(nil), b.tracks...)
	b.lsLoaded = true
	b.lsQuery = "nomatch"
	b.recomputeListeningStats()
	if cmd := b.handleListeningStatsKey(runeMsg("s")); cmd != nil || b.statusMsg != T("listening_empty") {
		t.Fatalf("empty listening cmd=%v status=%q", cmd, b.statusMsg)
	}
}
