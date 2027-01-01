package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListMissingFilterPersists(t *testing.T) {
	a, _ := missingFilterApp(t)
	st := a.st
	a.handlePlaylistListKey(runeMsg("M"))
	if !a.plListMissingOnly {
		t.Fatal("M did not enable missing-only filter")
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistListMissingOnly); raw != store.ValFavoritesOnlyYes {
		t.Fatalf("playlist_list_missing_only = %q, want %q", raw, store.ValFavoritesOnlyYes)
	}
	if raw, _ := st.GetSetting(store.KeyFavoritesOnly); raw != "" {
		t.Fatalf("local favorites_only changed to %q", raw)
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistFavoritesOnly); raw != "" {
		t.Fatalf("playlist_favorites_only changed to %q", raw)
	}
	// Toggle off persists 0.
	a.handlePlaylistListKey(runeMsg("M"))
	if raw, _ := st.GetSetting(store.KeyPlaylistListMissingOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("playlist_list_missing_only after off = %q", raw)
	}
	// Esc clearing the filter writes 0 back.
	if err := st.SetSetting(store.KeyPlaylistListMissingOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	a.plListMissingOnly = true
	a.rebuildPlaylistListFilter(a.currentPlaylist().ID)
	a.handlePlaylistListKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.plListMissingOnly {
		t.Fatal("Esc did not clear missing-only filter")
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistListMissingOnly); raw != store.ValFavoritesOnlyNo {
		t.Fatalf("Esc did not persist 0: %q", raw)
	}
}

func TestPlaylistListMissingFilterRestoresAtStartup(t *testing.T) {
	a, _ := missingFilterApp(t)
	st := a.st
	if err := st.SetSetting(store.KeyPlaylistListMissingOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	prefs := restorePreferences(st)
	if !prefs.plListMissingOnly {
		t.Fatal("restorePreferences did not read playlist_list_missing_only")
	}
	if prefs.favoritesOnly || prefs.plFavoritesOnly {
		t.Fatalf("missing-only leaked into favorites filters: local=%v playlist=%v", prefs.favoritesOnly, prefs.plFavoritesOnly)
	}
	if err := st.SetSetting(store.KeyPlaylistListMissingOnly, "bogus"); err != nil {
		t.Fatal(err)
	}
	if restorePreferences(st).plListMissingOnly {
		t.Fatal("invalid playlist_list_missing_only should default off")
	}
	// A restored app filters the list after the playlists load.
	b := testApp()
	b.st = st
	b.W, b.H = 120, 30
	b.activeTab = tabPlaylist
	b.depth = playlistDepthList
	if err := st.SetSetting(store.KeyPlaylistListMissingOnly, store.ValFavoritesOnlyYes); err != nil {
		t.Fatal(err)
	}
	b.plListMissingOnly = restorePreferences(st).plListMissingOnly
	b.playlists = a.playlists
	b.playlists[1].MissingCount = 2
	b.playlists[2].MissingCount = 0
	b.playlists[3].MissingCount = 1
	_, _ = b.Update(playlistsLoadedMsg{playlists: b.playlists})
	b.refreshPlaylistListFilter("")
	if got := strings.Join(visiblePlaylistNames(b), ","); got != "Alpha,Charlie" {
		t.Fatalf("restored visible = %s, want Alpha,Charlie", got)
	}
}
