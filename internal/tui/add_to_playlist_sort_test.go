package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func addSortApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/addsort.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	plZ, _ := st.CreatePlaylist("Zebra")
	plA, _ := st.CreatePlaylist("Alpha")
	plM, _ := st.CreatePlaylist("Mid")
	// Give Mid more tracks than the others and Alpha an older timestamp.
	for i, pl := range []store.Playlist{plZ, plA, plM} {
		_ = i
		_ = pl
	}
	if err := st.AddTrackToPlaylist(plM.ID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	a := testApp(tr)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.playlists = pls
	a.openAddToPlaylistOverlay([]string{"t1"})
	return a, st
}

func TestAddToPlaylistOverlaySortCycleFilterAndReverse(t *testing.T) {
	a, st := addSortApp(t)
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("overlay = %v", a.activeOvl)
	}
	// Manual order matches the playlist list: Favorites first? GetPlaylists
	// includes Favorites only when the store has it; record names here.
	names := func() []string {
		out := make([]string, 0, a.ovlPlaylistViewLen())
		for i := 0; i < a.ovlPlaylistViewLen(); i++ {
			out = append(out, a.ovlPlaylistAt(i).Name)
		}
		return out
	}
	manual := names()
	// o → name ascending.
	a.handleAddToPlaylistKey(runeMsg("o"))
	if a.ovlSortOrder != playlistListSortName {
		t.Fatalf("sort order = %v, want name", a.ovlSortOrder)
	}
	got := names()
	// Playlist named Favorites (created lazily) sorts alphabetically in name order.
	for i := 1; i < len(got); i++ {
		if strings.ToLower(got[i-1]) > strings.ToLower(got[i]) {
			t.Fatalf("name sort not ascending: %v", got)
		}
	}
	if !strings.Contains(a.statusMsg, "Name") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Cursor stays on the same playlist when possible.
	a.ovlPlCursor = len(got) - 1
	idBefore := a.ovlPlaylistAt(a.ovlPlCursor).ID
	a.handleAddToPlaylistKey(runeMsg("O"))
	if !a.ovlSortDesc {
		t.Fatal("O did not toggle descending")
	}
	if a.ovlPlaylistAt(a.ovlPlCursor).ID != idBefore {
		t.Fatalf("cursor moved off playlist after O: %s -> %s", idBefore, a.ovlPlaylistAt(a.ovlPlCursor).ID)
	}
	desc := names()
	if len(desc) > 1 && strings.ToLower(desc[0]) < strings.ToLower(desc[len(desc)-1]) {
		t.Fatalf("descending sort looks ascending: %v", desc)
	}
	// V reverses the display without changing the underlying playlist list.
	before, _ := st.GetPlaylists()
	a.handleAddToPlaylistKey(runeMsg("V"))
	rev := names()
	if len(rev) > 1 && rev[0] != desc[len(desc)-1] {
		t.Fatalf("reverse = %v, want reverse of %v", rev, desc)
	}
	after, _ := st.GetPlaylists()
	if len(before) != len(after) || before[0].Name != after[0].Name {
		t.Fatalf("overlay sort mutated playlist list: %v -> %v", before, after)
	}
	// Filter first, then sort only the matches.
	a.activeOvl = overlayAddToPlaylist
	a.searchInput.SetValue("a")
	a.applyOvlPlaylistFilter()
	a.activeOvl = overlayAddToPlaylistSearch
	matched := a.ovlPlaylistViewLen()
	if matched == 0 || matched == len(manual) {
		t.Fatalf("filter matched %d rows", matched)
	}
	for i := 0; i < a.ovlPlaylistViewLen(); i++ {
		if !strings.Contains(strings.ToLower(a.ovlPlaylistAt(i).Name), "a") {
			t.Fatalf("filtered row %q lacks query", a.ovlPlaylistAt(i).Name)
		}
	}
	// Cycle through tracks / duration / added / missing / back to name.
	for i := 0; i < 4; i++ {
		a.handleAddToPlaylistKey(runeMsg("o"))
	}
	if a.ovlSortOrder != playlistListSortName {
		t.Fatalf("sort order after full cycle = %v, want name", a.ovlSortOrder)
	}
	// Title renders a sort chip while a non-default order is active.
	a.activeOvl = overlayAddToPlaylist
	a.ovlSortRev = false
	a.ovlSortDesc = false
	plain := auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(plain, playlistListSortLabel(playlistListSortName)) {
		t.Fatalf("overlay title missing sort chip:\n%s", plain)
	}
	a.ovlSortDesc = true
	plain = auditANSI.ReplaceAllString(a.renderAddToPlaylistOverlay(), "")
	if !strings.Contains(plain, T("sort_desc_suffix")) {
		t.Fatalf("overlay title missing descending chip:\n%s", plain)
	}
}

func TestAddToPlaylistOverlaySortPersistsAcrossReopen(t *testing.T) {
	a, st := addSortApp(t)
	a.handleAddToPlaylistKey(runeMsg("o"))
	a.handleAddToPlaylistKey(runeMsg("O"))
	a.handleAddToPlaylistKey(runeMsg("V"))
	if a.ovlSortOrder == playlistListSortDefault && !a.ovlSortDesc && !a.ovlSortRev {
		t.Fatal("setup: sort not changed")
	}
	wantOrder, wantDesc, wantRev := a.ovlSortOrder, a.ovlSortDesc, a.ovlSortRev
	if raw, _ := st.GetSetting(store.KeyAddOvlSort); raw != playlistListSortValue(wantOrder) {
		t.Fatalf("add_to_playlist_sort = %q, want %q", raw, playlistListSortValue(wantOrder))
	}
	if raw, _ := st.GetSetting(store.KeyAddOvlSortDesc); raw != store.ValSortDescYes {
		t.Fatalf("add_to_playlist_sort_desc = %q, want 1", raw)
	}
	if raw, _ := st.GetSetting(store.KeyAddOvlRev); raw != store.ValSortDescYes {
		t.Fatalf("add_to_playlist_rev = %q, want 1", raw)
	}
	if raw, _ := st.GetSetting(store.KeyPlaylistListSort); raw != "" {
		t.Fatalf("playlist_list_sort changed to %q", raw)
	}
	a.closeOverlay()
	a.openAddToPlaylistOverlay([]string{"t1"})
	if a.ovlSortOrder != wantOrder || a.ovlSortDesc != wantDesc || a.ovlSortRev != wantRev {
		t.Fatalf("reopen sort state = order=%v desc=%v rev=%v, want %v %v %v",
			a.ovlSortOrder, a.ovlSortDesc, a.ovlSortRev, wantOrder, wantDesc, wantRev)
	}
	// Restore helper reads the saved sort and falls back to manual on junk.
	prefs := restorePreferences(st)
	if prefs.ovlSortOrder != wantOrder || !prefs.ovlSortDesc || !prefs.ovlSortRev {
		t.Fatalf("restorePreferences = order=%v desc=%v rev=%v", prefs.ovlSortOrder, prefs.ovlSortDesc, prefs.ovlSortRev)
	}
	if prefs.plListSort != playlistListSortDefault || prefs.plListSortDesc {
		t.Fatalf("playlist list sort restored from overlay keys: %v %v", prefs.plListSort, prefs.plListSortDesc)
	}
	if err := st.SetSetting(store.KeyAddOvlSort, "bogus"); err != nil {
		t.Fatal(err)
	}
	if got := restorePreferences(st).ovlSortOrder; got != playlistListSortDefault {
		t.Fatalf("invalid add_to_playlist_sort restored as %v, want default", got)
	}
}

func TestAddToPlaylistOverlaySortKeysResolve(t *testing.T) {
	a, _ := addSortApp(t)
	scopes := []Scope{scopeOverlayAddList, scopeGlobal}
	for key, want := range map[string]ActionID{
		"o": actionPlaylistListSort,
		"O": actionPlaylistListSortDesc,
		"V": actionPlaylistListReverse,
	} {
		got, ok := registry.Resolve(scopes, runeMsg(key), a)
		if !ok || got != want {
			t.Fatalf("overlay key %q resolved to %q, want %s", key, got, want)
		}
	}
	_ = tea.KeyEnter
	_ = time.Now
}
