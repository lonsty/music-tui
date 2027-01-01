package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playlistListDedupeApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "a-mp3", Path: "/m/a.mp3", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "MP3"},
		{ID: "a-flac", Path: "/m/a.flac", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC"},
		{ID: "b-wav", Path: "/m/b.wav", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "WAV"},
		{ID: "c-mp3", Path: "/m/c.mp3", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "MP3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EnsureFavorites(); err != nil {
		t.Fatal(err)
	}
	road, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a-mp3", "b-wav", "a-flac", "c-mp3"} {
		if err := st.AddTrackToPlaylist(road.ID, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	clean, err := st.CreatePlaylist("Clean")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(clean.ID, "c-mp3", 0); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a.playlists = pls
	a.listCursor = 0
	return a, st
}

func playlistStoredIDs(t *testing.T, st *store.Store, name string) string {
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
	return strings.Join(ids, ",")
}

func TestPlaylistListDedupeAllAndUndo(t *testing.T) {
	a, st := playlistListDedupeApp(t)
	if got := playlistStoredIDs(t, st, "Road"); got != "a-mp3,b-wav,a-flac,c-mp3" {
		t.Fatalf("before = %s", got)
	}
	cmd := a.handlePlaylistListKey(runeMsg("D"))
	if cmd == nil {
		t.Fatal("D in playlist list returned nil")
	}
	msg, ok := cmd().(playlistsDedupedMsg)
	if !ok {
		t.Fatalf("cmd returned %T, want playlistsDedupedMsg", cmd())
	}
	// Highest quality copy kept: FLAC over MP3, WAV over MP3, first on ties.
	if got := playlistStoredIDs(t, st, "Road"); got != "b-wav,a-flac" {
		t.Fatalf("after dedupe = %s, want b-wav,a-flac", got)
	}
	a.Update(msg)
	if a.dedupeAllUndo == nil {
		t.Fatal("dedupe-all did not arm undo snapshot")
	}
	if want := "Deduplicated 1 playlists: removed 2 tracks"; a.statusMsg != want {
		t.Fatalf("status = %q, want %q", a.statusMsg, want)
	}
	// Undo restores the original order.  (The playlist list reload is run
	// first like Bubble Tea would; the reload does not touch the snapshot.)
	load := a.handlePlaylistListKey(runeMsg("G"))
	if load != nil {
		a.Update(load())
	}
	undo := a.handlePlaylistListKey(runeMsg("u"))
	if undo == nil {
		t.Fatal("u after dedupe-all returned nil")
	}
	umsg, ok := undo().(playlistsLoadedMsg)
	if !ok {
		t.Fatalf("undo returned %T, want playlistsLoadedMsg", undo())
	}
	if umsg.successMsg != "Restored 1 playlists" {
		t.Fatalf("undo status = %q snap=%+v stored=%s", umsg.successMsg, a.dedupeAllUndo, playlistStoredIDs(t, st, "Road"))
	}
	if got := playlistStoredIDs(t, st, "Road"); got != "a-mp3,b-wav,a-flac,c-mp3" {
		t.Fatalf("after undo = %s", got)
	}
	if a.dedupeAllUndo != nil {
		t.Fatal("undo snapshot not cleared")
	}
}

func TestPlaylistListDedupeNoneShowsMessage(t *testing.T) {
	a, st := playlistListDedupeApp(t)
	// Dedupe once, then dedupe again: nothing left to remove.
	cmd := a.handlePlaylistListKey(runeMsg("D"))
	_, _ = a.Update(cmd())
	a.dedupeAllUndo = nil
	cmd = a.handlePlaylistListKey(runeMsg("D"))
	if cmd == nil {
		t.Fatal("second D returned nil")
	}
	_, _ = a.Update(cmd())
	if a.statusMsg != T("playlist_list_dedupe_none") {
		t.Fatalf("status = %q, want %q", a.statusMsg, T("playlist_list_dedupe_none"))
	}
	if a.dedupeAllUndo != nil {
		t.Fatal("no-op dedupe armed undo snapshot")
	}
	if got := playlistStoredIDs(t, st, "Road"); got != "b-wav,a-flac" {
		t.Fatalf("stored order changed: %s", got)
	}
}

func TestPlaylistListDedupeUndoExpires(t *testing.T) {
	a, st := playlistListDedupeApp(t)
	cmd := a.handlePlaylistListKey(runeMsg("D"))
	_, _ = a.Update(cmd())
	a.dedupeAllUndo.expiresAt = time.Now().Add(-time.Second)
	undo := a.handlePlaylistListKey(runeMsg("u"))
	if undo != nil {
		t.Fatal("expired undo returned a command")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status = %q, want undo_expired", a.statusMsg)
	}
	if got := playlistStoredIDs(t, st, "Road"); got != "b-wav,a-flac" {
		t.Fatalf("expired undo changed store: %s", got)
	}
}

func TestPlaylistListDedupeResolvesAndKeyTable(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("D"), a); !ok || got != actionPlaylistListDedupeAll {
		t.Fatalf("playlist list D resolved to %q (ok=%v), want %s", got, ok, actionPlaylistListDedupeAll)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("D"), a); !ok || got != actionPlaylistDedupe {
		t.Fatalf("playlist tracks D resolved to %q (ok=%v), want %s", got, ok, actionPlaylistDedupe)
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("D"), a); !ok || got != actionQueueDedupe {
		t.Fatalf("queue D resolved to %q (ok=%v), want %s", got, ok, actionQueueDedupe)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Deduplicate all playlists") {
		t.Fatal("README key table missing playlist-list dedupe action")
	}
	_ = tea.KeyMsg{}
}
