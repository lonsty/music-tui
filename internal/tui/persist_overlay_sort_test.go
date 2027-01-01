package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestRecentAndTopPlayedSortPrefsPersistAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := recentSortTestApp()
	a.st = st
	a.handleRecentKey(runeMsg("o")) // title
	a.handleRecentKey(runeMsg("O")) // desc on
	got, err := st.GetSetting(store.KeyRecentSort)
	if err != nil || got != "title" {
		t.Fatalf("recent_sort = %q, %v", got, err)
	}
	got, err = st.GetSetting(store.KeyRecentSortDesc)
	if err != nil || got != store.ValSortDescYes {
		t.Fatalf("recent_sort_desc = %q, %v", got, err)
	}
	b := NewApp(nil, st, "/music", nil, nil)
	if b.recentSort != recentSortTitle || !b.recentSortDesc {
		t.Fatalf("NewApp recent sort = %v/%v", b.recentSort, b.recentSortDesc)
	}

	c := topPlayedSortTestApp()
	c.st = st
	c.handleTopPlayedKey(runeMsg("o")) // title
	c.handleTopPlayedKey(runeMsg("o")) // artist
	got, err = st.GetSetting(store.KeyTopPlayedSort)
	if err != nil || got != "artist" {
		t.Fatalf("top_played_sort = %q, %v", got, err)
	}
	d := NewApp(nil, st, "/music", nil, nil)
	if d.tpSort != topPlayedSortArtist || d.tpSortDesc {
		t.Fatalf("NewApp top played sort = %v/%v", d.tpSort, d.tpSortDesc)
	}
}

func TestRecentLoadedAppliesRestoredSort(t *testing.T) {
	a := recentSortTestApp()
	a.recentSort = recentSortTitle
	now := time.Now()
	cmd := func() any {
		return recentLoadedMsg{
			tracks: a.recentTracks,
			times:  []time.Time{now, now.Add(-time.Hour), now.Add(-2 * time.Hour)},
		}
	}
	_, _ = a.Update(cmd())
	if got := recentSortIDs(a); got != "r3,r2,r1" {
		t.Fatalf("after reload = %s, want title order r3,r2,r1", got)
	}
}

func TestDuplicatesSortPrefPersistsAcrossRestart(t *testing.T) {
	st := openSettingsStore(t)
	a := duplicatesSortApp(t)
	a.st = st
	a.handleKey(runeMsg("o")) // count
	a.handleKey(runeMsg("O")) // desc
	got, err := st.GetSetting(store.KeyDuplicatesSort)
	if err != nil || got != "count" {
		t.Fatalf("duplicates_sort = %q, %v", got, err)
	}
	got, err = st.GetSetting(store.KeyDuplicatesSortDesc)
	if err != nil || got != store.ValSortDescYes {
		t.Fatalf("duplicates_sort_desc = %q, %v", got, err)
	}
	b := NewApp(nil, st, "/music", a.tracks, nil)
	b.W, b.H = 100, 30
	b.handleKey(runeMsg("7"))
	if b.dupSort != duplicatesSortCount || !b.dupSortDesc {
		t.Fatalf("reopened sort = %v/%v", b.dupSort, b.dupSortDesc)
	}
	if got := strings.Join(duplicatesDisplayTitles(b), ","); got != "Red,Green,Blue" {
		t.Fatalf("reopened order = %q, want count desc", got)
	}
}

func TestOverlaySortInvalidPersistedFallsBackToDefaults(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"bogus", "recent"}, {"", "recent"}, {"rating", "rating"},
	} {
		if got := recentSortValue(parseRecentSort(tc.raw)); got != tc.want {
			t.Errorf("recent %q -> %q, want %q", tc.raw, got, tc.want)
		}
	}
	for _, tc := range []struct{ raw, want string }{
		{"bogus", "count"}, {"", "count"}, {"genre", "genre"},
	} {
		if got := topPlayedSortValue(parseTopPlayedSort(tc.raw)); got != tc.want {
			t.Errorf("top played %q -> %q, want %q", tc.raw, got, tc.want)
		}
	}
	for _, tc := range []struct{ raw, want string }{
		{"bogus", "identity"}, {"", "identity"}, {"quality", "quality"},
	} {
		if got := duplicatesSortValue(parseDuplicatesSort(tc.raw)); got != tc.want {
			t.Errorf("duplicates %q -> %q, want %q", tc.raw, got, tc.want)
		}
	}
	prefs := restorePreferencesMap(map[string]string{
		store.KeyRecentSort: "nope", store.KeyTopPlayedSort: "nope", store.KeyDuplicatesSort: "nope",
	})
	if prefs.recentSort != recentSortRecent || prefs.tpSort != topPlayedSortCount || prefs.dupSort != duplicatesSortIdentity {
		t.Fatalf("invalid prefs = %+v", prefs)
	}
}

func TestOverlaySortUndoRestoresDefaultPersisted(t *testing.T) {
	st := openSettingsStore(t)
	a := recentSortTestApp()
	a.st = st
	a.handleRecentKey(runeMsg("o")) // title
	if got, _ := st.GetSetting(store.KeyRecentSort); got != "title" {
		t.Fatalf("recent_sort = %q", got)
	}
	a.handleRecentKey(runeMsg("u"))
	if got, _ := st.GetSetting(store.KeyRecentSort); got != "recent" {
		t.Fatalf("after undo recent_sort = %q, want recent", got)
	}
	if got := recentSortIDs(a); got != "r1,r2,r3" {
		t.Fatalf("order after undo = %s", got)
	}
}
