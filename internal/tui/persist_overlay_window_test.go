package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestOverlayWindowParseAndValue(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"", 0}, {"0", 0}, {"1", 1}, {"7", 7}, {"30", 30}, {"90", 90}, {"365", 365},
		{" 7 ", 7}, {"-3", 0}, {"14", 0}, {"999", 0}, {"abc", 0}, {"7.5", 0},
	}
	for _, tc := range cases {
		if got := parseWindowDays(tc.raw); got != tc.want {
			t.Errorf("parseWindowDays(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
	for _, d := range []int{0, 1, 7, 30, 90, 365} {
		if got := windowDaysValue(d); got == "" {
			t.Errorf("windowDaysValue(%d) empty", d)
		}
	}
	if windowDaysValue(30) != "30" {
		t.Errorf("windowDaysValue(30) = %q", windowDaysValue(30))
	}
}

func TestRecentWindowPersistsAcrossCloseAndRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := recentSortTestApp()
	a.st = st
	a.activeOvl = overlayRecent
	a.handleRecentKey(runeMsg("d")) // 1 day
	a.handleRecentKey(runeMsg("d")) // 7 days
	if a.recentDays != 7 {
		t.Fatalf("recentDays = %d, want 7", a.recentDays)
	}
	got, err := st.GetSetting(store.KeyRecentDays)
	if err != nil || got != "7" {
		t.Fatalf("recent_days = %q, %v", got, err)
	}
	a.closeOverlay()
	if a.recentDays != 7 {
		t.Fatalf("recentDays after close = %d, want 7", a.recentDays)
	}
	b := NewApp(nil, st, "/music", a.tracks, nil)
	if b.recentDays != 7 {
		t.Fatalf("NewApp recentDays = %d, want 7", b.recentDays)
	}
	// Reopening keeps the persisted window and computes the windowed view.
	b.W, b.H = 100, 30
	b.recentLoaded = true
	now := time.Now()
	b.recentTracks = a.tracks
	b.recentTimes = []time.Time{now, now.AddDate(0, 0, -20), now.AddDate(0, 0, -2)}
	_ = b.handleKey(runeMsg("5")) // opens the recent overlay; window is kept
	if b.recentDays != 7 {
		t.Fatalf("reopen recentDays = %d, want 7", b.recentDays)
	}
	if b.recentViewLen() != 2 {
		t.Fatalf("reopen windowed view = %d, want 2 (7-day window)", b.recentViewLen())
	}
}

func TestTopPlayedWindowPersistsAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := topPlayedSortTestApp()
	a.st = st
	a.activeOvl = overlayTopPlayed
	a.handleTopPlayedKey(runeMsg("d")) // 1 day
	a.handleTopPlayedKey(runeMsg("d")) // 7 days
	got, err := st.GetSetting(store.KeyTopPlayedDays)
	if err != nil || got != "7" {
		t.Fatalf("top_played_days = %q, %v", got, err)
	}
	b := NewApp(nil, st, "/music", a.tracks, nil)
	if b.tpDays != 7 {
		t.Fatalf("NewApp tpDays = %d, want 7", b.tpDays)
	}
}

func TestListeningStatsWindowPersistsAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	oldNow := listeningStatsNow
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	listeningStatsNow = func() time.Time { return now }
	t.Cleanup(func() { listeningStatsNow = oldNow })
	a, _ := newListeningStatsApp(t)
	a.st = st
	openListeningStats(t, a)
	a.handleListeningStatsKey(runeMsg("d")) // 1 day
	a.handleListeningStatsKey(runeMsg("d")) // 7 days
	got, err := st.GetSetting(store.KeyListeningStatsDays)
	if err != nil || got != "7" {
		t.Fatalf("listening_stats_days = %q, %v", got, err)
	}
	a.closeOverlay()
	if a.lsDays != 7 {
		t.Fatalf("lsDays after close = %d, want 7", a.lsDays)
	}
	b := NewApp(nil, st, "/music", a.tracks, nil)
	if b.lsDays != 7 {
		t.Fatalf("NewApp lsDays = %d, want 7", b.lsDays)
	}
}

func TestOverlayWindowInvalidPersistedFallsBackToAllTime(t *testing.T) {
	prefs := restorePreferencesMap(map[string]string{
		store.KeyRecentDays:         "bogus",
		store.KeyTopPlayedDays:      "14",
		store.KeyListeningStatsDays: "-7",
	})
	if prefs.recentDays != 0 || prefs.tpDays != 0 || prefs.lsDays != 0 {
		t.Fatalf("invalid windows = %d/%d/%d, want 0/0/0", prefs.recentDays, prefs.tpDays, prefs.lsDays)
	}
	prefs = restorePreferencesMap(map[string]string{
		store.KeyRecentDays:         "30",
		store.KeyTopPlayedDays:      "365",
		store.KeyListeningStatsDays: "1",
	})
	if prefs.recentDays != 30 || prefs.tpDays != 365 || prefs.lsDays != 1 {
		t.Fatalf("restored windows = %d/%d/%d, want 30/365/1", prefs.recentDays, prefs.tpDays, prefs.lsDays)
	}
}
