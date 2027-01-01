package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sortPlaylistTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Zebra", Artist: "B", Album: "Beta", Year: "2001", TrackNumber: "2", Duration: 3 * time.Minute, FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "apple", Artist: "A", Album: "Gamma", Year: "1999", TrackNumber: "3", Duration: 5 * time.Minute, FileFormat: "FLAC"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Album", Artist: "A", Album: "Alpha", Year: "", TrackNumber: "1", Duration: 2 * time.Minute, FileFormat: "WAV"},
		{ID: "t4", Path: "/m/4.mp3", Title: "middle", Artist: "C", Album: "Delta", Year: "2005", TrackNumber: "1", Duration: 4 * time.Minute, FileFormat: "OGG"},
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
	// Initial playlist order deliberately unrelated to the test track slice.
	initial := []library.Track{tracks[0], tracks[3], tracks[1], tracks[2]}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: store.FavoritesPlaylistID, Name: "Favorites"}, pl}
	a.plTracks = append([]library.Track(nil), initial...)
	a.listCursor = 1
	return a, st
}

func playlistIDs(tracks []library.Track) string {
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return strings.Join(ids, ",")
}

func TestPlaylistSortCyclesAndPersists(t *testing.T) {
	a, st := sortPlaylistTestApp(t)
	pl := a.currentPlaylist()
	beforeLocalSort := a.sortOrder

	// First press: default order is artist/album -> next is title.
	a.trackCursor = 2 // "apple" (t2) is initially at index 2
	cmd := a.handlePlaylistTracksKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("o returned nil command")
	}
	if a.plSortOrder != library.SortTitle {
		t.Fatalf("plSortOrder = %v, want SortTitle", a.plSortOrder)
	}
	// Title order is case-insensitive: Album (t3), apple (t2), middle (t4), Zebra (t1).
	if got := playlistIDs(a.plTracks); got != "t3,t2,t4,t1" {
		t.Fatalf("title-sorted playlist = %s, want t3,t2,t4,t1", got)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after title sort = %d, want 1 (follows t2)", a.trackCursor)
	}
	if !strings.Contains(a.statusMsg, "Title") {
		t.Fatalf("status = %q, want Title label", a.statusMsg)
	}
	if a.sortOrder != beforeLocalSort {
		t.Fatalf("local sort order changed from %v to %v", beforeLocalSort, a.sortOrder)
	}
	msg := cmd().(playlistTracksLoadedMsg)
	if msg.err != nil {
		t.Fatalf("sort err = %v", msg.err)
	}
	if msg.playlistID != pl.ID {
		t.Fatalf("msg playlist = %q, want %q", msg.playlistID, pl.ID)
	}
	stored, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := playlistIDs(stored); got != "t3,t2,t4,t1" {
		t.Fatalf("stored playlist = %s, want t3,t2,t4,t1", got)
	}
	// Applying the reload message keeps the sorted order and the cursor.
	a.Update(msg)
	if got := playlistIDs(a.plTracks); got != "t3,t2,t4,t1" {
		t.Fatalf("playlist after reload = %s, want t3,t2,t4,t1", got)
	}
	if a.trackCursor != 1 {
		t.Fatalf("cursor after reload = %d, want 1", a.trackCursor)
	}

	// Second press: title -> album.  Album order: Alpha (t3), Beta (t1),
	// Delta (t4), Gamma (t2); the cursor keeps following t2.
	cmd = a.handlePlaylistTracksKey(runeMsg("o"))
	if a.plSortOrder != library.SortAlbum {
		t.Fatalf("plSortOrder = %v, want SortAlbum", a.plSortOrder)
	}
	if a.plTracks[0].ID != "t3" { // Alpha
		t.Fatalf("album-sorted first = %q, want t3 (Alpha)", a.plTracks[0].ID)
	}
	if cmd == nil {
		t.Fatal("second o returned nil")
	}
	a.Update(cmd())
	stored, _ = st.GetPlaylistTracks(pl.ID)
	if stored[0].ID != "t3" {
		t.Fatalf("stored album order first = %q, want t3", stored[0].ID)
	}

	// Press through the remaining orders: year, duration, format, back to default.
	for _, want := range []library.SortOrder{library.SortYear, library.SortDuration, library.SortFormat, library.SortRecentlyAdded, library.SortGenre, library.SortPlayCount, library.SortRating, library.SortLastPlayed, library.SortArtistAlbum} {
		c := a.handlePlaylistTracksKey(runeMsg("o"))
		if a.plSortOrder != want {
			t.Fatalf("plSortOrder = %v, want %v", a.plSortOrder, want)
		}
		if c != nil {
			a.Update(c())
		}
	}
	// Artist/album order: artist A, year 1999 (t2) before missing year (t3),
	// then artist B (t1), artist C (t4).
	if got := playlistIDs(a.plTracks); got != "t2,t3,t1,t4" {
		t.Fatalf("default-sorted playlist = %s, want t2,t3,t1,t4", got)
	}
	if a.sortOrder != beforeLocalSort {
		t.Fatalf("local sort order changed during playlist sort cycle")
	}
}

func TestPlaylistSortClearsFilterAndKeepsCursor(t *testing.T) {
	a, _ := sortPlaylistTestApp(t)
	a.searchInput.SetValue("apple")
	a.applyPlaylistFilter()
	if a.plFiltered == nil || a.playlistViewLen() != 1 {
		t.Fatalf("setup filter view = %d, want 1", a.playlistViewLen())
	}
	cmd := a.handlePlaylistTracksKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("o under filter returned nil")
	}
	if a.plFiltered != nil || a.plSearchQuery != "" || a.searchInput.Value() != "" {
		t.Fatalf("filter not cleared: query=%q filtered=%v input=%q", a.plSearchQuery, a.plFiltered, a.searchInput.Value())
	}
	a.Update(cmd())
	if a.playlistViewLen() != 4 {
		t.Fatalf("view after sort = %d, want 4", a.playlistViewLen())
	}
	// t2 ("apple") is the track that was selected under the filter; title sort
	// keeps the cursor on it.
	if got, ok := a.playlistCursorTrack(); !ok || got.ID != "t2" {
		t.Fatalf("cursor track after sort = %q ok=%v, want t2", got.ID, ok)
	}
}

func TestPlaylistSortEmptyNoop(t *testing.T) {
	a, _ := sortPlaylistTestApp(t)
	a.plTracks = nil
	if cmd := a.handlePlaylistTracksKey(runeMsg("o")); cmd != nil {
		t.Fatal("o on empty playlist returned a command")
	}
	if a.plSortOrder != library.SortArtistAlbum {
		t.Fatalf("empty playlist changed sort order to %v", a.plSortOrder)
	}
}

func TestPlaylistSortStoreErrorSurfaced(t *testing.T) {
	a, _ := sortPlaylistTestApp(t)
	// Point the playlist list cursor at a playlist ID that does not exist so
	// ReorderPlaylist fails and the error is surfaced through the reload msg.
	a.playlists[1].ID = "missing-playlist"
	a.plTracks = []library.Track{{ID: "t1", Title: "Zebra"}}
	cmd := a.handlePlaylistTracksKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("o returned nil")
	}
	msg := cmd().(playlistTracksLoadedMsg)
	if msg.err == nil {
		t.Fatal("expected reorder error for unknown playlist")
	}
}

func TestPlaylistSortKeymapAndREADMEEntry(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, runeMsg("o"), a); !ok || got != actionPlaylistSort {
		t.Fatalf("o in playlist tracks resolved to %q ok=%v, want %s", got, ok, actionPlaylistSort)
	}
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeTracklist, scopeGlobal}, runeMsg("o"), a); !ok || got != actionCycleSort {
		t.Fatalf("o in local tracks resolved to %q ok=%v, want %s", got, ok, actionCycleSort)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("o"), a); ok && got == actionPlaylistSort {
		t.Fatal("o in playlist list resolved to playlist.sort")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Sort playlist tracks") {
		t.Fatal("README key table missing Sort playlist tracks")
	}
}
