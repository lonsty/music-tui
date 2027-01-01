package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func saveQueueTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	for _, id := range []string{"t1", "t2", "t3"} {
		if err := st.UpsertTrack(library.Track{ID: id, Path: "/m/" + id + ".mp3", Title: id}, 1); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(
		library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
	)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t2", "t3", "t1"}
	a.cursor = 1
	a.activeOvl = overlayQueue
	return a, st
}

func TestQueueSavePlaylistCreatesFocusedPlaylist(t *testing.T) {
	a, st := saveQueueTestApp(t)
	cmd := a.handleQueueKey(runeMsg("s"))
	if cmd == nil {
		t.Fatal("s in queue overlay returned nil command")
	}
	msg := cmd().(queueSavedMsg)
	if msg.err != nil {
		t.Fatalf("save err = %v", msg.err)
	}
	if msg.name != "Queue" || msg.count != 3 {
		t.Fatalf("msg = %+v, want Queue/3", msg)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "Saved 3 tracks to Queue") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Queue, filter and overlay are untouched.
	if strings.Join(a.ids, ",") != "t2,t3,t1" || a.cursor != 1 || a.activeOvl != overlayQueue {
		t.Fatalf("queue state changed: ids=%v cursor=%d ovl=%v", a.ids, a.cursor, a.activeOvl)
	}
	pl, err := st.GetPlaylistByName("Queue")
	if err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	var ids []string
	for _, tr := range tracks {
		ids = append(ids, tr.ID)
	}
	if strings.Join(ids, ",") != "t2,t3,t1" {
		t.Fatalf("saved order = %v, want [t2 t3 t1]", ids)
	}
	// Saving again suffixes the name.
	msg = a.handleQueueKey(runeMsg("s"))().(queueSavedMsg)
	if msg.err != nil || msg.name != "Queue (2)" {
		t.Fatalf("second save = %+v", msg)
	}
}

func TestQueueSavePlaylistUnderFilterSavesVisibleTracks(t *testing.T) {
	a, st := saveQueueTestApp(t)
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	if a.queueViewLen() != 1 {
		t.Fatalf("filtered view = %d, want 1", a.queueViewLen())
	}
	msg := a.handleQueueKey(runeMsg("s"))().(queueSavedMsg)
	if msg.err != nil || msg.count != 1 {
		t.Fatalf("filtered save = %+v, want 1", msg)
	}
	pl, _ := st.GetPlaylistByName("Queue")
	tracks, _ := st.GetPlaylistTracks(pl.ID)
	if len(tracks) != 1 || tracks[0].ID != "t3" {
		t.Fatalf("saved tracks = %+v, want [t3]", tracks)
	}
	// Filter stays active and the queue itself is untouched.
	if a.qQuery != "three" || a.queueViewLen() != 1 || strings.Join(a.ids, ",") != "t2,t3,t1" {
		t.Fatalf("filter or queue changed: q=%q view=%d ids=%v", a.qQuery, a.queueViewLen(), a.ids)
	}
	// A broader filter keeps visible entries in display order.
	b, st2 := saveQueueTestApp(t)
	b.searchInput.SetValue("-one")
	b.applyQueueFilter()
	if b.queueViewLen() != 2 {
		t.Fatalf("filtered view = %d, want 2", b.queueViewLen())
	}
	msg = b.handleQueueKey(runeMsg("s"))().(queueSavedMsg)
	if msg.err != nil || msg.count != 2 {
		t.Fatalf("filtered save 2 = %+v", msg)
	}
	pl2, _ := st2.GetPlaylistByName("Queue")
	got, _ := st2.GetPlaylistTracks(pl2.ID)
	if len(got) != 2 || got[0].ID != "t2" || got[1].ID != "t3" {
		t.Fatalf("saved visible order = %+v, want t2,t3", got)
	}
}

func TestQueueSavePlaylistUnderFilterNoMatchIsEmpty(t *testing.T) {
	a, st := saveQueueTestApp(t)
	a.searchInput.SetValue("nomatchhere")
	a.applyQueueFilter()
	if a.queueViewLen() != 0 {
		t.Fatalf("filtered view = %d, want 0", a.queueViewLen())
	}
	if cmd := a.handleQueueKey(runeMsg("s")); cmd != nil {
		t.Fatal("s with empty filtered view returned a command")
	}
	if a.statusMsg != T("queue_empty") {
		t.Fatalf("status = %q, want queue empty", a.statusMsg)
	}
	pls, _ := st.GetPlaylists()
	if len(pls) != 1 || pls[0].ID != store.FavoritesPlaylistID {
		t.Fatalf("empty filtered save created playlists: %+v", pls)
	}
}

func TestQueueSavePlaylistEmptyQueue(t *testing.T) {
	a, st := saveQueueTestApp(t)
	a.ids = nil
	if cmd := a.handleQueueKey(runeMsg("s")); cmd != nil {
		t.Fatal("s on empty queue returned a command")
	}
	if a.statusMsg != T("queue_empty") {
		t.Fatalf("status = %q, want queue empty", a.statusMsg)
	}
	pls, _ := st.GetPlaylists()
	if len(pls) != 1 || pls[0].ID != store.FavoritesPlaylistID {
		t.Fatalf("empty queue created playlists: %+v", pls)
	}
}

func TestQueueSavePlaylistNilStoreError(t *testing.T) {
	a := testApp(library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	a.ids = []string{"t1"}
	a.activeOvl = overlayQueue
	msg := a.handleQueueKey(runeMsg("s"))().(queueSavedMsg)
	if msg.err == nil {
		t.Fatal("nil store save should error")
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, "Save failed") {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestQueueSavePlaylistKeymapAndReadme(t *testing.T) {
	a, _ := saveQueueTestApp(t)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("s"), a); !ok || got != actionQueueSavePlaylist {
		t.Fatalf("s in queue overlay resolved to %q, want %s", got, actionQueueSavePlaylist)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Save queue as playlist") {
		t.Fatal("README key table missing Save queue as playlist")
	}
	// The binding is only in the queue overlay scope.
	b := testApp()
	b.activeTab = tabLocal
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("s"), b); ok {
		t.Fatalf("s in local tracks resolved to %q, want unbound", got)
	}
}
