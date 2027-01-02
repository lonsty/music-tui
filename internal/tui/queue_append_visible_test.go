package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func queueVisibleTestApp(t *testing.T, names ...string) (*App, *store.Store, []library.Track) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := make([]library.Track, len(names))
	for i, n := range names {
		tracks[i] = library.Track{ID: "t" + string(rune('1'+i)), Title: n, Artist: "Artist", Path: "/m/" + n + ".mp3"}
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	return a, st, tracks
}

func TestAppendVisibleSearchResultsToQueue(t *testing.T) {
	a, _, _ := queueVisibleTestApp(t, "Alpha", "Bravo", "Charlie")
	// Filter to Alpha and Charlie only.
	a.searchInput.SetValue("-bravo")
	a.applyFilter()
	if a.filteredLen() != 2 {
		t.Fatalf("filtered = %d, want 2", a.filteredLen())
	}
	if action, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || action != actionQueueAppendVisible {
		t.Fatalf("A resolved to %q ok=%v", action, ok)
	}
	a.handleKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t3" {
		t.Fatalf("queue = %s, want t1,t3", got)
	}
	if !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status = %q, want count", a.statusMsg)
	}
	if a.undoClear == nil {
		t.Fatal("append visible did not arm undo snapshot")
	}
	// Re-pressing A with everything already queued leaves the queue and
	// snapshot untouched.
	before := append([]string(nil), a.undoClear.ids...)
	a.statusMsg = ""
	a.handleKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t3" {
		t.Fatalf("queue after repeat = %s", got)
	}
	if a.statusMsg != T("queue_duplicate") {
		t.Fatalf("status after repeat = %q, want duplicate", a.statusMsg)
	}
	if strings.Join(a.undoClear.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("undo snapshot overwritten: %v vs %v", a.undoClear.ids, before)
	}
	// Undo through the queue overlay restores the empty queue.
	a.activeOvl = overlayQueue
	a.undoClear.expiresAt = time.Now().Add(time.Minute)
	a.handleQueueKey(runeMsg("u"))
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
}

func TestAppendVisibleFavoritesAndDrilldown(t *testing.T) {
	a, st, tracks := queueVisibleTestApp(t, "Alpha", "Bravo", "Charlie")
	// Only favorited Alpha and Bravo.
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t2", 1); err != nil {
		t.Fatal(err)
	}
	msg := a.cmdLoadFavoritesSet()().(favoritesSetLoadedMsg)
	a.Update(msg)
	a.toggleFavoritesOnly()
	if a.filteredLen() != 2 {
		t.Fatalf("favorites filtered = %d", a.filteredLen())
	}
	a.handleKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("queue = %s, want t1,t2", got)
	}
	// Drilldown restricts to the album subset as well.
	b, _, _ := queueVisibleTestApp(t, "Alpha", "Bravo", "Charlie")
	b.drilldown = &groupRef{kind: libraryViewAlbums, key: "Album", ids: map[string]bool{"t2": true, "t3": true}}
	b.applyFilter()
	b.handleKey(runeMsg("A"))
	if got := strings.Join(b.ids, ","); got != "t2,t3" {
		t.Fatalf("drilldown queue = %s, want t2,t3", got)
	}
	_ = tracks
}

func TestAppendVisiblePlaylistTracksLevel(t *testing.T) {
	a, st, _ := queueVisibleTestApp(t, "Alpha", "Bravo", "Charlie")
	if _, _, err := st.CreatePlaylistFromTrackIDs("Road", []string{"t3", "t1", "t2"}); err != nil {
		t.Fatal(err)
	}
	a.playlists = []store.Playlist{{ID: "pl-road", Name: "Road"}, {ID: store.FavoritesPlaylistID, Name: "Favorites"}}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.plTracks = []library.Track{{ID: "t3", Title: "Charlie"}, {ID: "t1", Title: "Alpha"}, {ID: "t2", Title: "Bravo"}}
	a.plTotalDurDirty = true
	a.trackCursor = 0
	a.handlePlaylistTracksKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t3,t1,t2" {
		t.Fatalf("playlist queue = %s, want t3,t1,t2", got)
	}
	// Search filter inside the playlist track level limits the batch: reset
	// the queue and filter to Alpha + Bravo.
	a.ids = nil
	a.undoClear = nil
	// plTracks entries here carry only ID/Title; use a query matching titles.
	a.plTracks[0].Title = "Charlie"
	a.plTracks[1].Title = "Alpha"
	a.plTracks[2].Title = "Bravo"
	for i := range a.plTracks {
		a.plTracks[i].Artist = "Artist"
	}
	a.searchInput.SetValue("-charlie")
	a.applyPlaylistFilter()
	if a.playlistViewLen() != 2 {
		t.Fatalf("playlist filtered = %d", a.playlistViewLen())
	}
	a.handlePlaylistTracksKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("filtered playlist queue = %s, want t1,t2", got)
	}
}

func TestAppendVisibleEmptyListNoop(t *testing.T) {
	a, _, _ := queueVisibleTestApp(t, "Alpha")
	a.ids = []string{"keep"}
	a.searchInput.SetValue("nomatch")
	a.applyFilter()
	if a.filteredLen() != 0 {
		t.Fatalf("filtered = %d, want 0", a.filteredLen())
	}
	a.handleKey(runeMsg("A"))
	if strings.Join(a.ids, ",") != "keep" {
		t.Fatalf("queue changed: %v", a.ids)
	}
	if a.undoClear != nil {
		t.Fatal("empty visible list should not arm undo")
	}
}

func TestAppendVisibleKeymapScope(t *testing.T) {
	a, _, _ := queueVisibleTestApp(t, "Alpha")
	// Queue overlay does not resolve A to queue.append_visible (its visible
	// entries are already queued), while the history/stats overlay search
	// input scopes keep A as plain text input.
	a.activeOvl = overlayQueue
	if action, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); ok && action == actionQueueAppendVisible {
		t.Fatal("queue overlay should not resolve A to queue.append_visible")
	}
	for _, ovl := range []overlay{overlayRecentSearch, overlayTopPlayedSearch, overlayDuplicatesSearch, overlayListeningStatsSearch} {
		a.activeOvl = ovl
		if action, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); ok && action == actionQueueAppendVisible {
			t.Fatalf("overlay %v search scope resolved A to queue.append_visible", ovl)
		}
	}
	a.activeOvl = overlayHelp
	if action, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); ok && action == actionQueueAppendVisible {
		t.Fatal("help overlay should not resolve A to queue.append_visible")
	}
}
