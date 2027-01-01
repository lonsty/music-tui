package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestLocalAddedWindowPersistsAcrossRestart(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	old := addedWindowNow
	addedWindowNow = func() time.Time { return now }
	t.Cleanup(func() { addedWindowNow = old })
	tracks := []library.Track{
		{ID: "today", Path: "/m/today.mp3", Title: "Today", Artist: "A", AddedAt: now.Add(-time.Hour)},
		{ID: "week", Path: "/m/week.mp3", Title: "Week", Artist: "B", AddedAt: now.Add(-5 * 24 * time.Hour)},
		{ID: "month", Path: "/m/month.mp3", Title: "Month", Artist: "C", AddedAt: now.Add(-20 * 24 * time.Hour)},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 110, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.applyFilter()
	a.handleKey(runeMsg("N")) // 1 day
	a.handleKey(runeMsg("N")) // 7 days
	if a.addedWindowDays != 7 || len(a.filteredIdxs) != 2 {
		t.Fatalf("window=%d filtered=%d, want 7/2", a.addedWindowDays, len(a.filteredIdxs))
	}
	if raw, _ := st.GetSetting(store.KeyLocalAddedWindowDays); raw != "7" {
		t.Fatalf("setting = %q, want 7", raw)
	}
	// A fresh app restores the window and filters on startup.
	b := NewApp(nil, st, "/music", tracks, nil)
	b.W, b.H = 110, 30
	b.activeTab = tabLocal
	b.view = libraryViewTracks
	b.st = st
	b.applyFilter()
	if b.addedWindowDays != 7 {
		t.Fatalf("restored window = %d, want 7", b.addedWindowDays)
	}
	if len(b.filteredIdxs) != 2 {
		t.Fatalf("restored filtered = %d, want 2", len(b.filteredIdxs))
	}
	// Esc clears the window and writes 0 back.
	b.handleKey(runeMsg("esc"))
	if b.addedWindowDays != 0 || len(b.filteredIdxs) != 3 {
		t.Fatalf("after esc window=%d filtered=%d", b.addedWindowDays, len(b.filteredIdxs))
	}
	if raw, _ := st.GetSetting(store.KeyLocalAddedWindowDays); raw != "0" {
		t.Fatalf("setting after esc = %q, want 0", raw)
	}
	c := NewApp(nil, st, "/music", tracks, nil)
	if c.addedWindowDays != 0 {
		t.Fatalf("restart after esc window = %d, want 0", c.addedWindowDays)
	}
}

func TestLocalAddedWindowInvalidSettingFallsBackToAll(t *testing.T) {
	prefs := restorePreferencesMap(map[string]string{store.KeyLocalAddedWindowDays: "14"})
	if prefs.addedWindowDays != 0 {
		t.Fatalf("invalid window = %d, want 0", prefs.addedWindowDays)
	}
	prefs = restorePreferencesMap(map[string]string{store.KeyLocalAddedWindowDays: "365"})
	if prefs.addedWindowDays != 365 {
		t.Fatalf("restored window = %d, want 365", prefs.addedWindowDays)
	}
}
