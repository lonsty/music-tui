package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// playlistListAppendApp builds a playlist-list app with two populated
// playlists and an empty Favorites playlist.  Duplicate is created with the
// tracks [t1, t2] to exercise cross-playlist duplicate handling.
func playlistListAppendApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3", "t4", "t5"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: "Song " + id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(name string, ids ...string) store.Playlist {
		pl, err := st.CreatePlaylist(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, id := range ids {
			if err := st.AddTrackToPlaylist(pl.ID, id, i); err != nil {
				t.Fatal(err)
			}
		}
		return pl
	}
	mk("Alpha", "t2", "t1")
	mk("Beta", "t4", "t2")
	mk("Gamma", "t5")
	a := testApp()
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.Update(a.cmdLoadPlaylists()())
	return a, st
}

func TestPlaylistListAppendVisibleAll(t *testing.T) {
	a, st := playlistListAppendApp(t)
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in playlist list = %q ok=%v, want queue.append_visible", got, ok)
	}
	cmd := a.handlePlaylistListKey(runeMsg("A"))
	if cmd == nil {
		t.Fatal("A in playlist list returned nil command")
	}
	msg := cmd().(playlistListQueuedMsg)
	if msg.err != nil {
		t.Fatalf("cmd err = %v", msg.err)
	}
	a.Update(msg)
	// Display order: Favorites (empty), Alpha (t2, t1), Beta (t4, t2), Gamma (t5).
	// t2 repeats inside Beta and is skipped; result t2,t1,t4,t5.
	if got := strings.Join(a.ids, ","); got != "t2,t1,t4,t5" {
		t.Fatalf("queue = %s, want t2,t1,t4,t5", got)
	}
	if a.statusMsg != "Queued 4 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if raw, _ := st.GetSetting(store.KeyQueueIDs); raw != `["t2","t1","t4","t5"]` {
		t.Fatalf("persisted queue_ids = %q", raw)
	}
	if a.undoClear == nil {
		t.Fatal("append visible did not arm undo snapshot")
	}
	// Repeating A with everything queued reports duplicate and keeps the snapshot.
	before := append([]string(nil), a.undoClear.ids...)
	a.statusMsg = ""
	cmd = a.handlePlaylistListKey(runeMsg("A"))
	a.Update(cmd().(playlistListQueuedMsg))
	if a.statusMsg != T("queue_duplicate") {
		t.Fatalf("repeat status = %q, want duplicate", a.statusMsg)
	}
	if strings.Join(a.undoClear.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("undo snapshot overwritten: %v vs %v", a.undoClear.ids, before)
	}
	// Undo through the queue overlay restores the empty queue.
	a.activeOvl = overlayQueue
	if cmd := a.handleQueueKey(runeMsg("u")); cmd != nil {
		_ = cmd
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
}

func TestPlaylistListAppendVisibleRespectsQueryAndMissingFilter(t *testing.T) {
	a, st := playlistListAppendApp(t)
	// Name query narrows the visible playlists to those containing "ta":
	// only Beta matches.
	a.plListQuery = "ta"
	a.rebuildPlaylistListFilter("")
	if a.playlistListViewLen() != 1 || a.playlistListAt(0).Name != "Beta" {
		t.Fatalf("query visible = %d", a.playlistListViewLen())
	}
	cmd := a.handlePlaylistListKey(runeMsg("A"))
	a.Update(cmd().(playlistListQueuedMsg))
	if got := strings.Join(a.ids, ","); got != "t4,t2" {
		t.Fatalf("query queue = %s, want t4,t2", got)
	}

	// Missing-only filter keeps only playlists with MissingCount > 0; mark
	// Gamma as missing while Alpha/Beta have none.
	gamma, err := st.GetPlaylistByName("Gamma")
	if err != nil {
		t.Fatal(err)
	}
	alpha, err := st.GetPlaylistByName("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	a.ids = nil
	a.plListQuery = ""
	a.playlists = []store.Playlist{
		{ID: alpha.ID, Name: "Alpha", MissingCount: 0},
		{ID: gamma.ID, Name: "Gamma", MissingCount: 2},
	}
	a.plListMissingOnly = true
	a.rebuildPlaylistListFilter("")
	if a.playlistListViewLen() != 1 || a.playlistListAt(0).ID != gamma.ID {
		t.Fatalf("missing filter visible = %d", a.playlistListViewLen())
	}
	cmd = a.handlePlaylistListKey(runeMsg("A"))
	a.Update(cmd().(playlistListQueuedMsg))
	if got := strings.Join(a.ids, ","); got != "t5" {
		t.Fatalf("missing-only queue = %s, want t5", got)
	}
}

func TestPlaylistListAppendVisibleEmptyAndError(t *testing.T) {
	a, _ := playlistListAppendApp(t)
	// No visible playlists: silent no-op.
	a.playlists = nil
	a.plListFiltered = nil
	a.searchInput.SetValue("zzz")
	a.applyPlaylistListFilter()
	a.ids = []string{"keep"}
	a.statusMsg = ""
	if cmd := a.handlePlaylistListKey(runeMsg("A")); cmd != nil {
		t.Fatalf("empty list A returned cmd %v", cmd)
	}
	if strings.Join(a.ids, ",") != "keep" || a.statusMsg != "" {
		t.Fatalf("empty list changed state: ids=%v status=%q", a.ids, a.statusMsg)
	}
	// Error message from the load command is surfaced without touching the queue.
	a.playlists = []store.Playlist{{ID: "p1", Name: "Alpha"}}
	a.plListFiltered = nil
	a.Update(playlistListQueuedMsg{err: errors.New("boom")})
	if a.statusMsg != T("playlist_load_error") || strings.Join(a.ids, ",") != "keep" {
		t.Fatalf("error handling: status=%q ids=%v", a.statusMsg, a.ids)
	}
}

func TestPlaylistListAppendVisibleSkipsMissingTracks(t *testing.T) {
	a, st := playlistListAppendApp(t)
	// Remove t1 from the library so Alpha's GetPlaylistTracks drops it.
	if _, err := st.DeleteTracksByID([]string{"t1"}); err != nil {
		t.Fatal(err)
	}
	alpha, err := st.GetPlaylistByName("Alpha")
	if err != nil {
		t.Fatal(err)
	}
	a.playlists = []store.Playlist{{ID: alpha.ID, Name: "Alpha"}}
	a.plListFiltered = nil
	cmd := a.handlePlaylistListKey(runeMsg("A"))
	a.Update(cmd().(playlistListQueuedMsg))
	if got := strings.Join(a.ids, ","); got != "t2" {
		t.Fatalf("queue = %s, want t2 (missing t1 skipped)", got)
	}
}
