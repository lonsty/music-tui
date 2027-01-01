package tui

import (
	"strings"
	"testing"
	"time"
)

func TestPlaylistListSortCyclesAndPersists(t *testing.T) {
	a, _ := reorderTestApp(t)
	// Favorites, Alpha, Bravo, Charlie; cursor on Charlie.
	a.listCursor = 3
	if a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("setup cursor = %q", a.currentPlaylist().Name)
	}
	// First o sorts by name: Alpha, Bravo, Charlie (already name order, but
	// cursor must stay on Charlie and the undo snapshot must be armed).
	cmd := a.handlePlaylistListKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("o returned no command")
	}
	if a.statusMsg != "Sort: Name" && a.statusMsg != "排序：名称" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after name sort = %s", got)
	}
	if a.currentPlaylist().Name != "Charlie" {
		t.Fatalf("cursor after sort = %q, want Charlie", a.currentPlaylist().Name)
	}
	a.Update(cmd())

	// Second o sorts by tracks desc (all 0 -> stable: Alpha, Bravo, Charlie).
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Tracks" && a.statusMsg != "排序：曲目数" {
		t.Fatalf("status after second o = %q", a.statusMsg)
	}
	a.Update(cmd())

	// Third o sorts by duration desc, fourth by added asc.
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Duration" && a.statusMsg != "排序：时长" {
		t.Fatalf("status after third o = %q", a.statusMsg)
	}
	a.Update(cmd())
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Added" && a.statusMsg != "排序：创建时间" {
		t.Fatalf("status after fourth o = %q", a.statusMsg)
	}
	a.Update(cmd())
	// Fifth o sorts by missing count, sixth wraps to name.
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Missing" && a.statusMsg != "排序：缺失" {
		t.Fatalf("status after missing sort = %q", a.statusMsg)
	}
	a.Update(cmd())
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Name" && a.statusMsg != "排序：名称" {
		t.Fatalf("status after wrap = %q", a.statusMsg)
	}
	if cmd == nil {
		t.Fatal("wrap o returned nil")
	}
}

func TestPlaylistListSortByTracksNameAndUndo(t *testing.T) {
	a, st := reorderTestApp(t)
	// Give Bravo 2 tracks, Alpha 1, Charlie 0.
	if err := st.AddTrackToPlaylist(a.playlists[2].ID, "t1", 0); err != nil { // Bravo
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(a.playlists[2].ID, "t2", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(a.playlists[1].ID, "t1", 0); err != nil { // Alpha
		t.Fatal(err)
	}
	// Reload counts.
	pls, _ := st.GetPlaylists()
	a.playlists = pls
	a.listCursor = 1 // Alpha

	// First o -> name sort.
	cmd := a.handlePlaylistListKey(runeMsg("o"))
	a.Update(cmd())
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("name sort = %s", got)
	}
	// Second o -> tracks desc: Bravo (2), Alpha (1), Charlie (0).
	a.listCursor = 1 // Alpha
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if got := strings.Join(listNames(a), ","); got != "Favorites,Bravo,Alpha,Charlie" {
		t.Fatalf("tracks sort = %s", got)
	}
	if a.currentPlaylist().Name != "Alpha" {
		t.Fatalf("cursor after tracks sort = %q, want Alpha", a.currentPlaylist().Name)
	}
	a.Update(cmd())
	// Undo -> back to name order (Favorites, Alpha, Bravo, Charlie).
	undo := a.handlePlaylistListKey(runeMsg("u"))
	if undo == nil {
		t.Fatal("u returned nil")
	}
	msg, ok := undo().(playlistsLoadedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("undo msg = %#v", msg)
	}
	a.Update(msg)
	if got := strings.Join(listNames(a), ","); got != "Favorites,Alpha,Bravo,Charlie" {
		t.Fatalf("after undo = %s", got)
	}
	if a.currentPlaylist().Name != "Alpha" {
		t.Fatalf("cursor after undo = %q, want Alpha", a.currentPlaylist().Name)
	}
	pls, _ = st.GetPlaylists()
	if pls[1].Name != "Alpha" || pls[2].Name != "Bravo" || pls[3].Name != "Charlie" {
		t.Fatalf("store order = %s,%s,%s", pls[1].Name, pls[2].Name, pls[3].Name)
	}
}

func TestPlaylistListSortAddedAndNoop(t *testing.T) {
	a, _ := reorderTestApp(t)
	// Set distinct CreatedAt values: Charlie oldest, Bravo middle, Alpha newest.
	a.playlists[1].CreatedAt = time.Unix(300, 0) // Alpha
	a.playlists[2].CreatedAt = time.Unix(200, 0) // Bravo
	a.playlists[3].CreatedAt = time.Unix(100, 0) // Charlie
	// Cycle: name, tracks, duration, added, missing.
	for i := 0; i < 4; i++ {
		cmd := a.handlePlaylistListKey(runeMsg("o"))
		if cmd == nil {
			t.Fatalf("o #%d returned nil", i+1)
		}
	}
	if got := strings.Join(listNames(a), ","); got != "Favorites,Charlie,Bravo,Alpha" {
		t.Fatalf("added sort = %s", got)
	}
	// Fifth o sorts by missing count (all 0 -> stable), sixth wraps to name.
	cmd := a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Missing" && a.statusMsg != "排序：缺失" {
		t.Fatalf("status after missing sort = %q", a.statusMsg)
	}
	a.Update(cmd)
	cmd = a.handlePlaylistListKey(runeMsg("o"))
	if a.statusMsg != "Sort: Name" && a.statusMsg != "排序：名称" {
		t.Fatalf("status after wrap = %q", a.statusMsg)
	}
	a.Update(cmd)

	// Single non-Favorites playlist: silent no-op.
	b, _ := reorderTestApp(t)
	b.playlists = b.playlists[:2]
	b.undoDelete = nil
	b.statusMsg = ""
	if cmd := b.handlePlaylistListKey(runeMsg("o")); cmd != nil {
		t.Fatal("o with one non-favorites returned a command")
	}
	if b.statusMsg != "" || b.undoDelete != nil {
		t.Fatalf("noop changed state: status=%q undo=%+v", b.statusMsg, b.undoDelete)
	}
}

func TestPlaylistListSortKeymap(t *testing.T) {
	a, _ := reorderTestApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("o"), a); !ok || got != actionPlaylistListSort {
		t.Fatalf("o in playlist list = %q, want %s", got, actionPlaylistListSort)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("o"), a); !ok || got != actionPlaylistSort {
		t.Fatalf("o in playlist tracks = %q, want %s", got, actionPlaylistSort)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Sort playlist list") {
		t.Fatal("README key table missing playlist.list_sort")
	}
}
