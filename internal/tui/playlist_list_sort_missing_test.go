package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestPlaylistListSortByMissing(t *testing.T) {
	a, _ := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie with missing counts 0, 2, 0, 1.
	a.playlists[1].MissingCount = 2 // Alpha
	a.playlists[2].MissingCount = 0 // Bravo
	a.playlists[3].MissingCount = 1 // Charlie
	a.listCursor = 1
	for i := 0; i < 5; i++ {
		cmd := a.handlePlaylistListKey(runeMsg("o"))
		if cmd == nil {
			t.Fatalf("o #%d returned nil", i+1)
		}
	}
	if a.plListSort != playlistListSortMissing {
		t.Fatalf("sort = %v, want missing", a.plListSort)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Charlie,Bravo" {
		t.Fatalf("missing sort = %s", got)
	}
	if a.currentPlaylist().Name != "Alpha" {
		t.Fatalf("cursor = %q, want Alpha", a.currentPlaylist().Name)
	}
	if !strings.Contains(a.statusMsg, T("sort_playlist_missing")) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// O reverses: fewest missing first.
	a.handlePlaylistListKey(runeMsg("O"))
	if got := strings.Join(listNames(a), ","); got != "Favorites,Bravo,Charlie,Alpha" {
		t.Fatalf("missing desc = %s", got)
	}
}

func TestAddToPlaylistOverlaySortByMissing(t *testing.T) {
	a, _ := addSortApp(t)
	// Give the three playlists distinct missing counts.
	for i := range a.ovlPlaylists {
		switch a.ovlPlaylists[i].Name {
		case "Zebra":
			a.ovlPlaylists[i].MissingCount = 3
		case "Alpha":
			a.ovlPlaylists[i].MissingCount = 1
		case "Mid":
			a.ovlPlaylists[i].MissingCount = 2
		}
	}
	a.ovlSortOrder = playlistListSortAdded
	a.ovlSortDesc = false
	a.ovlSortRev = false
	a.handleAddToPlaylistKey(runeMsg("o")) // missing
	if a.ovlSortOrder != playlistListSortMissing {
		t.Fatalf("overlay sort = %v, want missing", a.ovlSortOrder)
	}
	names := make([]string, 0, a.ovlPlaylistViewLen())
	for i := 0; i < a.ovlPlaylistViewLen(); i++ {
		names = append(names, a.ovlPlaylistAt(i).Name)
	}
	var seen []string
	for _, n := range names {
		if n == "Zebra" || n == "Alpha" || n == "Mid" {
			seen = append(seen, n)
		}
	}
	if strings.Join(seen, ",") != "Zebra,Mid,Alpha" {
		t.Fatalf("missing order = %v", seen)
	}
	a.handleAddToPlaylistKey(runeMsg("O"))
	names = names[:0]
	for i := 0; i < a.ovlPlaylistViewLen(); i++ {
		names = append(names, a.ovlPlaylistAt(i).Name)
	}
	seen = seen[:0]
	for _, n := range names {
		if n == "Zebra" || n == "Alpha" || n == "Mid" {
			seen = append(seen, n)
		}
	}
	if strings.Join(seen, ",") != "Alpha,Mid,Zebra" {
		t.Fatalf("missing desc order = %v", seen)
	}
	// Ensure the underlying playlist list order is untouched.
	before := []string{"Zebra", "Alpha", "Mid"}
	for i, want := range before {
		if a.playlists[i].Name != want {
			t.Fatalf("playlist list mutated: %+v", a.playlists)
		}
	}
}

func TestPlaylistListSortMissingPrefPersists(t *testing.T) {
	st := openSettingsStore(t)
	a := testApp()
	a.st = st
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{
		{ID: store.FavoritesPlaylistID},
		{ID: "p1", Name: "Alpha", TrackCount: 2},
		{ID: "p2", Name: "Beta", TrackCount: 1},
	}
	a.plListSort = playlistListSortAdded
	cmd := a.handlePlaylistListKey(runeMsg("o"))
	_ = cmd
	got, err := st.GetSetting(store.KeyPlaylistListSort)
	if err != nil || got != "missing" {
		t.Fatalf("playlist_list_sort = %q, %v", got, err)
	}
	prefs := restorePreferences(st)
	if prefs.plListSort != playlistListSortMissing {
		t.Fatalf("restored = %v, want missing", prefs.plListSort)
	}
}
