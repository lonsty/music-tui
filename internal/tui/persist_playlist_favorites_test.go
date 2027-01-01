package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistFavoritesOnlyPersistsAndRestores(t *testing.T) {
	a, st := playlistFavFilterApp(t)
	// Toggle on persists 1 without touching the Local setting.
	a.handlePlaylistTracksKey(runeMsg("F"))
	if !a.plFavoritesOnly {
		t.Fatal("F did not enable playlist favorites-only")
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistFavoritesOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("playlist_favorites_only = %q, want %q", raw, store.ValFavoritesOnlyYes)
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != "" {
		t.Fatalf("local favorites_only changed to %q", raw)
	}
	// Toggle off persists 0.
	a.handlePlaylistTracksKey(runeMsg("F"))
	if raw, _ := st.GetSetting(store.KeyPlaylistFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("playlist_favorites_only after off = %q", raw)
	}
	// Restore helper reads the key and treats bogus values as off.
	if err := st.SetSetting(store.KeyPlaylistFavoritesOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if !prefs.plFavoritesOnly {
		t.Fatal("restorePreferences did not read playlist_favorites_only")
	}
	if prefs.favoritesOnly {
		t.Fatal("playlist_favorites_only leaked into local favorites_only")
	}
	if err := st.SetSetting(store.KeyPlaylistFavoritesOnly, "bogus"); err != nil {
		t.Fatal(err)
	}
	if restorePreferences(st).plFavoritesOnly {
		t.Fatal("invalid playlist_favorites_only should default off")
	}
	// Esc clearing the filter writes 0 back.
	if err := st.SetSetting(store.KeyPlaylistFavoritesOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	a.plFavoritesOnly = true
	a.applyPlaylistFilter()
	a.handlePlaylistTracksKey(runeMsg("esc"))
	if a.plFavoritesOnly {
		t.Fatal("Esc did not clear playlist favorites-only")
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistFavoritesOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("Esc did not persist 0: %q", raw)
	}
}

func TestPlaylistFavoritesOnlyOpeningPlaylistHonoursSetting(t *testing.T) {
	a, st := playlistFavFilterApp(t)
	a.favoritesOnly = false
	a.plFavoritesOnly = true
	a.applyPlaylistFilter()
	a.listCursor = 1
	cmd := a.handlePlaylistListKey(runeMsg("enter"))
	if cmd == nil {
		t.Fatal("opening playlist returned nil cmd")
	}
	msg := cmd()
	_, _ = a.Update(msg)
	if !a.plFavoritesOnly {
		t.Fatal("loaded playlist cleared the persisted favorites-only filter")
	}
	if got := playlistViewIDs(a); got != "1" {
		t.Fatalf("filtered loaded playlist = %q, want 1", got)
	}
	if a.favoritesOnly {
		t.Fatal("local favorites_only changed")
	}
	// Returning to the list and opening another playlist keeps the preference
	// until Esc clears it.
	if err := st.SetSetting(store.KeyPlaylistFavoritesOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != "" {
		t.Fatalf("local favorites_only changed to %q", raw)
	}
}

func TestPlaylistFavoritesOnlyFilteredChipVisible(t *testing.T) {
	a, _ := playlistFavFilterApp(t)
	a.handlePlaylistTracksKey(runeMsg("F"))
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("playlist track header missing favorites-only chip:\n%s", out)
	}
}
