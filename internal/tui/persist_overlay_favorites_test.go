package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

// overlayFavPrefsStore returns a store seeded with the track set shared by
// the overlay tests and a small helper for reading the five overlay
// favorites-only settings.
func overlayFavPrefsStore(t *testing.T) *store.Store {
	t.Helper()
	st := openSettingsStore(t)
	for _, key := range []string{
		store.KeyQueueFavoritesOnly,
		store.KeyRecentFavoritesOnly,
		store.KeyTopPlayedFavoritesOnly,
		store.KeyDuplicatesFavoritesOnly,
		store.KeyListeningStatsFavoritesOnly,
	} {
		if raw, err := st.GetSetting(key); err != nil || raw != "" {
			t.Fatalf("default %s = %q, %v; want empty", key, raw, err)
		}
	}
	return st
}

func TestRestorePreferencesOverlayFavoritesDefaultsAndValues(t *testing.T) {
	prefs := restorePreferences(nil)
	if prefs.qFavoritesOnly || prefs.rFavoritesOnly || prefs.tpFavoritesOnly || prefs.dupFavoritesOnly || prefs.lsFavoritesOnly {
		t.Fatalf("nil store defaults = %+v", prefs)
	}
	st := overlayFavPrefsStore(t)
	prefs = restorePreferences(st)
	if prefs.qFavoritesOnly || prefs.rFavoritesOnly || prefs.tpFavoritesOnly || prefs.dupFavoritesOnly || prefs.lsFavoritesOnly {
		t.Fatalf("missing keys defaults = %+v", prefs)
	}
	keys := map[string]*bool{
		store.KeyQueueFavoritesOnly:          &prefs.qFavoritesOnly,
		store.KeyRecentFavoritesOnly:         &prefs.rFavoritesOnly,
		store.KeyTopPlayedFavoritesOnly:      &prefs.tpFavoritesOnly,
		store.KeyDuplicatesFavoritesOnly:     &prefs.dupFavoritesOnly,
		store.KeyListeningStatsFavoritesOnly: &prefs.lsFavoritesOnly,
	}
	for key, field := range keys {
		if err := st.SetSetting(key, store.ValFavoritesOnlyYes); err != nil {
			t.Fatal(err)
		}
		prefs = restorePreferences(st)
		if !*field {
			t.Fatalf("%s=1 not restored", key)
		}
		if err := st.SetSetting(key, "bogus"); err != nil {
			t.Fatal(err)
		}
		prefs = restorePreferences(st)
		if *field {
			t.Fatalf("%s=bogus restored as true", key)
		}
		if err := st.SetSetting(key, ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNewAppRestoresOverlayFavoritesFilters(t *testing.T) {
	st := overlayFavPrefsStore(t)
	for _, key := range []string{
		store.KeyQueueFavoritesOnly,
		store.KeyRecentFavoritesOnly,
		store.KeyTopPlayedFavoritesOnly,
		store.KeyDuplicatesFavoritesOnly,
		store.KeyListeningStatsFavoritesOnly,
	} {
		if err := st.SetSetting(key, store.ValFavoritesOnlyYes); err != nil {
			t.Fatal(err)
		}
	}
	a := NewApp(nil, st, "/music", nil, nil)
	if !a.qFavoritesOnly || !a.rFavoritesOnly || !a.tpFavoritesOnly || !a.dupFavoritesOnly || !a.lsFavoritesOnly {
		t.Fatalf("restored flags = q:%v r:%v tp:%v dup:%v ls:%v, want all true",
			a.qFavoritesOnly, a.rFavoritesOnly, a.tpFavoritesOnly, a.dupFavoritesOnly, a.lsFavoritesOnly)
	}
}

func TestQueueOverlayFavoritesOnlyPersists(t *testing.T) {
	st := openActionTestStore(t)
	a := queueFavTestApp(t, "t2")
	a.st = st
	a.handleQueueKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("queue_favorites_only = %q, want 1", raw)
	}
	// Close keeps the filter; reopening rebuilds the filtered view.
	a.handleQueueKey(runeMsg("esc"))
	if a.qFavoritesOnly || a.queueViewLen() != 3 {
		t.Fatalf("esc clear: fav=%v len=%d", a.qFavoritesOnly, a.queueViewLen())
	}
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("queue_favorites_only after esc = %q, want 0", raw)
	}
	a.handleQueueKey(runeMsg("F"))
	a.closeOverlay()
	if a.activeOvl != overlayNone || !a.qFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v, want favorites kept", a.activeOvl, a.qFavoritesOnly)
	}
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("queue_favorites_only after close = %q, want 1", raw)
	}
	// Reopen via key 4 rebuilds the favorites-only view.
	a.handleKey(runeMsg("4"))
	if a.activeOvl != overlayQueue || a.queueViewLen() != 1 || a.queueIDAt(0) != "t2" {
		t.Fatalf("reopen: ovl=%v len=%d id=%q", a.activeOvl, a.queueViewLen(), a.queueIDAt(0))
	}
	// Toggle off writes 0.
	a.handleKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("queue_favorites_only off = %q, want 0", raw)
	}
	// Cascade clears (reverse, shuffle, clear) write 0.
	a.handleKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("queue_favorites_only on again = %q", raw)
	}
	a.handleKey(runeMsg("V"))
	if a.qFavoritesOnly {
		t.Fatal("reverse did not clear favorites-only")
	}
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("queue_favorites_only after reverse = %q, want 0", raw)
	}
	a.handleKey(runeMsg("F"))
	a.handleKey(runeMsg("C"))
	if raw, _ := st.GetSetting(store.KeyQueueFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("queue_favorites_only after clear = %q, want 0", raw)
	}
	if raw, _ := st.GetSetting(store.KeyQueueHideSkipped); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("queue_hide_skipped changed to %q", raw)
	}
}

func TestRecentOverlayFavoritesOnlyPersists(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2": {}}
	a.handleRecentKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyRecentFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("recent_favorites_only = %q, want 1", raw)
	}
	// Close and reopen via key 5: filter still applied after data reload.
	a.closeOverlay()
	if a.activeOvl != overlayNone || !a.rFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v, want favorites kept", a.activeOvl, a.rFavoritesOnly)
	}
	_ = a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("reopen: len=%d id=%q", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
	// Esc clears favorites-only and writes 0 (overlay stays open).
	a.handleRecentKey(runeMsg("esc"))
	if a.rFavoritesOnly || a.activeOvl != overlayRecent {
		t.Fatalf("esc: fav=%v ovl=%v", a.rFavoritesOnly, a.activeOvl)
	}
	if raw, _ := st.GetSetting(store.KeyRecentFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("recent_favorites_only after esc = %q, want 0", raw)
	}
	// Toggle on then clear history: writes 0.
	a.handleRecentKey(runeMsg("F"))
	a.handleRecentKey(runeMsg("C"))
	if raw, _ := st.GetSetting(store.KeyRecentFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("recent_favorites_only after clear history = %q, want 0", raw)
	}
	// Other overlay keys untouched.
	for _, key := range []string{store.KeyQueueFavoritesOnly, store.KeyTopPlayedFavoritesOnly, store.KeyDuplicatesFavoritesOnly, store.KeyListeningStatsFavoritesOnly} {
		if raw, _ := st.GetSetting(key); raw != "" {
			t.Fatalf("%s unexpectedly written: %q", key, raw)
		}
	}
}

func TestTopPlayedOverlayFavoritesOnlyPersists(t *testing.T) {
	a, st := newTopPlayedApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2": {}}
	openTopPlayed(t, a)
	a.handleTopPlayedKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyTopPlayedFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("top_played_favorites_only = %q, want 1", raw)
	}
	a.closeOverlay()
	if a.activeOvl != overlayNone || !a.tpFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v, want kept", a.activeOvl, a.tpFavoritesOnly)
	}
	openTopPlayed(t, a)
	if a.topPlayedViewLen() != 1 || a.topPlayedAt(0).Track.ID != "t2" {
		t.Fatalf("reopen: len=%d", a.topPlayedViewLen())
	}
	a.handleTopPlayedKey(runeMsg("esc"))
	if raw, _ := st.GetSetting(store.KeyTopPlayedFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("top_played_favorites_only after esc = %q, want 0", raw)
	}
	a.handleTopPlayedKey(runeMsg("F"))
	a.handleTopPlayedKey(runeMsg("C"))
	if raw, _ := st.GetSetting(store.KeyTopPlayedFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("top_played_favorites_only after clear = %q, want 0", raw)
	}
}

func TestDuplicatesOverlayFavoritesOnlyPersists(t *testing.T) {
	st := openActionTestStore(t)
	a := duplicatesSortApp(t)
	a.st = st
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"r1": {}}
	a.handleDuplicatesKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyDuplicatesFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("duplicates_favorites_only = %q, want 1", raw)
	}
	a.closeOverlay()
	if a.activeOvl != overlayNone || !a.dupFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v, want kept", a.activeOvl, a.dupFavoritesOnly)
	}
	a.handleKey(runeMsg("7"))
	if a.duplicatesViewLen() != 1 {
		t.Fatalf("reopen: len=%d, want 1", a.duplicatesViewLen())
	}
	// Esc clears the favorites-only filter first and writes 0.
	a.handleDuplicatesKey(runeMsg("esc"))
	if a.dupFavoritesOnly || a.activeOvl != overlayDuplicates {
		t.Fatalf("esc: fav=%v ovl=%v", a.dupFavoritesOnly, a.activeOvl)
	}
	if raw, _ := st.GetSetting(store.KeyDuplicatesFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("duplicates_favorites_only after esc = %q, want 0", raw)
	}
	a.handleDuplicatesKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyDuplicatesFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("duplicates_favorites_only after toggle back on = %q, want 1", raw)
	}
	a.handleDuplicatesKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyDuplicatesFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("duplicates_favorites_only after toggle off = %q, want 0", raw)
	}
}

func TestListeningStatsOverlayFavoritesOnlyPersists(t *testing.T) {
	a, st := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t1": {}}
	a.handleListeningStatsKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyListeningStatsFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("listening_stats_favorites_only = %q, want 1", raw)
	}
	a.closeOverlay()
	if a.activeOvl != overlayNone || !a.lsFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v, want kept", a.activeOvl, a.lsFavoritesOnly)
	}
	openListeningStats(t, a)
	if a.lsStats.TotalPlays != 2 || len(a.lsStats.TopTracks) != 1 || a.lsStats.TopTracks[0].ID != "t1" {
		t.Fatalf("reopen stats = %+v", a.lsStats)
	}
	a.handleListeningStatsKey(runeMsg("esc"))
	if a.lsFavoritesOnly || a.activeOvl != overlayListeningStats {
		t.Fatalf("esc: fav=%v ovl=%v", a.lsFavoritesOnly, a.activeOvl)
	}
	if raw, _ := st.GetSetting(store.KeyListeningStatsFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("listening_stats_favorites_only after esc = %q, want 0", raw)
	}
	a.handleListeningStatsKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyListeningStatsFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("listening_stats_favorites_only after toggle on = %q, want 1", raw)
	}
	a.handleListeningStatsKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyListeningStatsFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("listening_stats_favorites_only after toggle off = %q, want 0", raw)
	}
}
