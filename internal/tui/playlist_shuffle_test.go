package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func shuffleTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three"},
		{ID: "t4", Path: "/m/4.mp3", Title: "Four"},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	pl, err := st.CreatePlaylist("Mix")
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range tracks {
		if err := st.AddTrackToPlaylist(pl.ID, tr.ID, 0); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, pl}
	a.plTracks = append([]library.Track(nil), tracks...)
	a.listCursor = 1
	return a, st
}

func TestPlaylistShufflePersistsSameTracks(t *testing.T) {
	a, st := shuffleTestApp(t)
	pl := a.currentPlaylist()
	before := map[string]bool{}
	for _, tr := range a.plTracks {
		before[tr.ID] = true
	}
	a.trackCursor = 2
	cmd := a.handlePlaylistTracksKey(runeMsg("S"))
	if cmd == nil {
		t.Fatal("S returned nil command")
	}
	msg := cmd().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatalf("shuffle err = %v", msg.err)
	}
	if !strings.Contains(a.statusMsg, "Shuffled 4 tracks") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.trackCursor != 0 {
		t.Fatalf("cursor after shuffle = %d, want 0", a.trackCursor)
	}
	if len(msg.tracks) != 4 {
		t.Fatalf("tracks after shuffle = %d, want 4", len(msg.tracks))
	}
	after := map[string]bool{}
	for _, tr := range msg.tracks {
		after[tr.ID] = true
	}
	for id := range before {
		if !after[id] {
			t.Fatalf("shuffle lost %q", id)
		}
	}
	// Persisted order matches the message.
	stored, _ := st.GetPlaylistTracks(pl.ID)
	for i := range stored {
		if stored[i].ID != msg.tracks[i].ID {
			t.Fatalf("stored[%d] = %q, cmd=%q", i, stored[i].ID, msg.tracks[i].ID)
		}
	}
}

func TestPlaylistShuffleClearsFilter(t *testing.T) {
	a, _ := shuffleTestApp(t)
	a.searchInput.SetValue("one")
	a.applyPlaylistFilter()
	if a.plFiltered == nil || a.playlistViewLen() != 1 {
		t.Fatalf("setup filter view=%d", a.playlistViewLen())
	}
	cmd := a.handlePlaylistTracksKey(runeMsg("S"))
	if cmd == nil {
		t.Fatal("S under filter returned nil")
	}
	if a.plFiltered != nil || a.plSearchQuery != "" {
		t.Fatalf("filter not cleared: %q %v", a.plSearchQuery, a.plFiltered)
	}
	if a.searchInput.Value() != "" {
		t.Fatalf("input not cleared: %q", a.searchInput.Value())
	}
	a.Update(cmd())
	if a.playlistViewLen() != 4 {
		t.Fatalf("view after shuffle = %d, want 4", a.playlistViewLen())
	}
}

func TestPlaylistShuffleEmptyOrSingleNoop(t *testing.T) {
	a, _ := shuffleTestApp(t)
	a.plTracks = a.plTracks[:1]
	if cmd := a.handlePlaylistTracksKey(runeMsg("S")); cmd != nil {
		t.Fatal("S on single-track playlist returned a command")
	}
	a.plTracks = nil
	if cmd := a.handlePlaylistTracksKey(runeMsg("S")); cmd != nil {
		t.Fatal("S on empty playlist returned a command")
	}
}

func TestPlaylistShuffleKeymapAndREADME(t *testing.T) {
	a, _ := shuffleTestApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("S"), a); !ok || got != actionPlaylistShuffle {
		t.Fatalf("S in playlist tracks resolved to %q, want %s", got, actionPlaylistShuffle)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Shuffle playlist order") {
		t.Fatal("README key table missing Shuffle playlist order")
	}
	b := testApp()
	b.activeTab = tabLocal
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("S"), b); !ok || got != actionShufflePlay {
		t.Fatalf("S in local tracks resolved to %q ok=%v, want %s", got, ok, actionShufflePlay)
	}
}
