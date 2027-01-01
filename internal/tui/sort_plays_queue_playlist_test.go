package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func playsSortTestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	st := openActionTestStore(t)
	tracks := []library.Track{
		{ID: "t1", Title: "Alpha", Artist: "A", Album: "One", FileFormat: "FLAC", Path: "/m/t1.flac"},
		{ID: "t2", Title: "Bravo", Artist: "B", Album: "Two", FileFormat: "MP3", Path: "/m/t2.mp3"},
		{ID: "t3", Title: "Charlie", Artist: "C", Album: "Three", FileFormat: "MP3", Path: "/m/t3.mp3"},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Unix(1700000000, 0)
	for i := 0; i < 4; i++ {
		if err := st.RecordPlayAt("t2", now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("t1", now); err != nil {
		t.Fatal(err)
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.playCounts = map[string]library.PlaySortStats{"t2": {Plays: 4}, "t1": {Plays: 1}}
	return a, st
}

func TestQueueSortByPlays(t *testing.T) {
	a, _ := playsSortTestApp(t)
	a.ids = []string{"t3", "t1", "t2"}
	a.cursor = 0
	a.queueSortOrder = library.SortGenre // next o -> SortPlayCount
	a.activeOvl = overlayQueue
	cmd := a.handleQueueKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("cycling queue sort to plays should return the count loader")
	}
	if a.queueSortOrder != library.SortPlayCount {
		t.Fatalf("queueSortOrder = %v, want SortPlayCount", a.queueSortOrder)
	}
	// t2 (4), t1 (1), t3 (unplayed last).
	if got := strings.Join(a.ids, ","); got != "t2,t1,t3" {
		t.Fatalf("queue after plays sort = %s, want t2,t1,t3", got)
	}
	if !strings.Contains(a.statusMsg, T("sort_plays")) {
		t.Fatalf("status = %q, want plays label", a.statusMsg)
	}
	// O reverses: t1 (1) before t2 (4), unplayed t3 stays last.
	a.handleQueueKey(runeMsg("O"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue after plays desc = %s, want t1,t2,t3", got)
	}
}

func TestPlaylistSortByPlays(t *testing.T) {
	a, st := playsSortTestApp(t)
	if _, _, err := st.CreatePlaylistFromTrackIDs("Road", []string{"t3", "t1", "t2"}); err != nil {
		t.Fatal(err)
	}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "pl-road", Name: "Road"}, {ID: store.FavoritesPlaylistID, Name: "Favorites"}}
	a.listCursor = 0
	a.plTracks = []library.Track{
		{ID: "t3", Title: "Charlie", Artist: "C"},
		{ID: "t1", Title: "Alpha", Artist: "A"},
		{ID: "t2", Title: "Bravo", Artist: "B"},
	}
	a.plTotalDurDirty = true
	a.plSortOrder = library.SortGenre // next o -> SortPlayCount
	cmd := a.handlePlaylistTracksKey(runeMsg("o"))
	if cmd == nil {
		t.Fatal("cycling playlist sort to plays should return a batch command")
	}
	if a.plSortOrder != library.SortPlayCount {
		t.Fatalf("plSortOrder = %v, want SortPlayCount", a.plSortOrder)
	}
	var ids []string
	for _, tr := range a.plTracks {
		ids = append(ids, tr.ID)
	}
	if got := strings.Join(ids, ","); got != "t2,t1,t3" {
		t.Fatalf("playlist after plays sort = %s, want t2,t1,t3", got)
	}
	// Reverse keeps unplayed last.
	a.handlePlaylistTracksKey(runeMsg("O"))
	ids = ids[:0]
	for _, tr := range a.plTracks {
		ids = append(ids, tr.ID)
	}
	if got := strings.Join(ids, ","); got != "t1,t2,t3" {
		t.Fatalf("playlist after plays desc = %s, want t1,t2,t3", got)
	}
}

func TestStatsClearInvalidatesPlayCountsForPlaysSort(t *testing.T) {
	a, st := playsSortTestApp(t)
	a.sortOrder = library.SortPlayCount
	a.cursorPos = 0
	msg := a.cmdClearPlayStats()()
	if _, ok := msg.(playCountsDirtyMsg); !ok {
		t.Fatalf("clear stats msg = %T, want playCountsDirtyMsg", msg)
	}
	// Simulate the empty snapshot the reload would return.
	a.playCounts = nil
	_, cmd := a.Update(weightedCountsLoadedMsg{counts: map[string]library.PlaySortStats{}})
	if cmd != nil {
		t.Fatal("no reload expected from weightedCountsLoadedMsg")
	}
	// All counts gone: order falls back to the default artist order.
	if got := strings.Join(localIDs(a), ","); got != "t1,t2,t3" {
		t.Fatalf("after clearing stats order = %s, want t1,t2,t3", got)
	}
	// RemovePlayStats and RestorePlayStats also report dirty counts.
	a.cmdRemovePlayStats("t2")
	b, _ := playsSortTestApp(t)
	if msg := b.cmdRemovePlayStats("t2")(); func() bool { _, ok := msg.(playCountsDirtyMsg); return ok }() != true {
		t.Fatalf("remove stats msg = %T, want playCountsDirtyMsg", msg)
	}
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		t.Fatal(err)
	}
	_ = entries
	c := testApp()
	c.st = st
	if msg := c.cmdRestorePlayStats(nil)(); func() bool { _, ok := msg.(playCountsDirtyMsg); return ok }() != false {
		// empty restore returns noopMsg by design
		t.Fatalf("empty restore msg = %T", msg)
	}
}
