package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestPlaylistListSortDescFromDefault(t *testing.T) {
	a, _ := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie.
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("setup = %s", got)
	}
	a.listCursor = 1 // Alpha
	cmd := a.handlePlaylistListKey(runeMsg("O"))
	if cmd == nil {
		t.Fatal("O returned nil")
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("after O = %s", got)
	}
	if a.currentPlaylist().Name != "Alpha" {
		t.Fatalf("cursor = %q, want Alpha", a.currentPlaylist().Name)
	}
	if !strings.Contains(a.statusMsg, T("sort_desc_suffix")) || !strings.Contains(a.statusMsg, T("sort_name")) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.Update(cmd())

	// Second O restores ascending name order.
	cmd = a.handlePlaylistListKey(runeMsg("O"))
	if strings.Contains(a.statusMsg, T("sort_desc_suffix")) {
		t.Fatalf("status should not show desc marker: %q", a.statusMsg)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after second O = %s", got)
	}
	a.Update(cmd())
}

func TestPlaylistListSortDescFromTracksAndUndo(t *testing.T) {
	a, st := reorderTestApp(t)
	// Bravo 2 tracks, Alpha 1, Charlie 0.
	if err := st.AddTrackToPlaylist(a.playlists[2].ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(a.playlists[2].ID, "t2", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(a.playlists[1].ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	pls, _ := st.GetPlaylists()
	a.playlists = pls
	a.listCursor = 1

	cmd := a.handlePlaylistListKey(runeMsg("o")) // name
	a.Update(cmd())
	cmd = a.handlePlaylistListKey(runeMsg("o")) // tracks desc
	a.Update(cmd())
	if got := strings.Join(listNames(a), ","); got != "Favorites,Bravo,Alpha,Charlie" {
		t.Fatalf("tracks sort = %s", got)
	}
	// O reverses the current tracks field: fewest first.
	cmd = a.handlePlaylistListKey(runeMsg("O"))
	if !strings.Contains(a.statusMsg, T("sort_desc_suffix")) || !strings.Contains(a.statusMsg, T("sort_playlist_tracks")) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.Update(cmd())
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Alpha,Bravo" {
		t.Fatalf("tracks desc reversed = %s", got)
	}
	// Undo within the window restores the pre-O order.
	if a.undoDelete == nil {
		t.Fatal("O did not arm undo snapshot")
	}
	a.undoDelete.expiresAt = time.Now().Add(time.Minute)
	cmd = a.handlePlaylistListKey(runeMsg("u"))
	if cmd == nil {
		t.Fatal("u returned nil")
	}
	a.Update(cmd())
	if got := strings.Join(listNames(a), ","); got != "Favorites,Bravo,Alpha,Charlie" {
		t.Fatalf("after undo = %s", got)
	}
}

func TestPlaylistListSortDescKeymap(t *testing.T) {
	a := sortTestApp()
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	scopes := a.activeScopes()
	for _, s := range scopes {
		if s == scopeLocalTracks || s == scopeOverlayQueue || s == scopePlaylistTracks {
			t.Fatalf("unexpected scope %s in playlist list", s)
		}
	}
	action, ok := registry.Resolve(scopes, runeMsg("O"), a)
	if !ok || action != actionPlaylistListSortDesc {
		t.Fatalf("O in playlist list = %q ok=%v, want %s", action, ok, actionPlaylistListSortDesc)
	}
	// Local tracks still resolves O to the library reverse action.
	b := sortTestApp()
	if action, ok := registry.Resolve(b.activeScopes(), runeMsg("O"), b); !ok || action != actionCycleSortDesc {
		t.Fatalf("O in local tracks = %q ok=%v", action, ok)
	}
	_ = library.SortArtistAlbum
}
