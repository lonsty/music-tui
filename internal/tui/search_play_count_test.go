package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func playCountSearchApp() *App {
	a := testApp(
		library.Track{ID: "t1", Title: "Never", Artist: "A"},
		library.Track{ID: "t2", Title: "Once", Artist: "B"},
		library.Track{ID: "t3", Title: "Thrice", Artist: "C"},
	)
	a.W, a.H = 100, 30
	a.playCounts = map[string]library.PlaySortStats{"t2": {Plays: 1}, "t3": {Plays: 3}}
	return a
}

func TestSearchPlayCountPrefixFiltersLocalList(t *testing.T) {
	a := playCountSearchApp()
	check := func(query, want string) {
		t.Helper()
		a.searchInput.SetValue(query)
		a.lastQuery = query
		a.applyFilter()
		var ids []string
		for i := 0; i < a.filteredLen(); i++ {
			ids = append(ids, a.filteredTrack(i).ID)
		}
		if got := strings.Join(ids, ","); got != want {
			t.Errorf("query %q matched %q, want %q", query, got, want)
		}
	}
	check("k:0", "t1")
	check("k:>=3", "t3")
	check("k:1..3", "t2,t3")
	check("-k:0", "t2,t3")
	check("k:abc", "")
}

func TestSearchPlayCountFiltersQueueRecentAndPlaylist(t *testing.T) {
	a := playCountSearchApp()
	a.ids = append(a.ids, "t1", "t2", "t3")
	a.qQuery = "k:0"
	a.rebuildQueueVisibleFilter()
	if a.queueViewLen() != 1 || a.queueIDAt(0) != "t1" {
		t.Fatalf("queue filter with k:0 = len %d", a.queueViewLen())
	}

	a.recentTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.activeOvl = overlayRecentSearch
	a.searchInput.SetValue("k:>=3")
	a.applyRecentFilter()
	if len(a.rFiltered) != 1 || a.rFiltered[0] != 2 {
		t.Fatalf("recent filter with k:>=3 = %v, want [2]", a.rFiltered)
	}

	a.activeOvl = overlaySearch
	a.plTracks = []library.Track{a.tracks[0], a.tracks[1], a.tracks[2]}
	a.searchInput.SetValue("k:1..3")
	a.applyPlaylistFilter()
	if len(a.plFiltered) != 2 {
		t.Fatalf("playlist filter with k:1..3 = %v, want 2 tracks", a.plFiltered)
	}
	a.activeOvl = overlayNone
}

func TestSearchPlayCountReloadsAfterPlayCountsDirty(t *testing.T) {
	a := playCountSearchApp()
	a.searchInput.SetValue("k:0")
	a.applyFilter()
	if a.filteredLen() != 1 {
		t.Fatalf("before dirty filteredLen = %d, want 1", a.filteredLen())
	}
	_, cmd := a.Update(playCountsDirtyMsg{})
	if cmd == nil {
		t.Fatal("k: query should trigger a play-count reload after a recorded play")
	}
	_, _ = a.Update(cmd())
	_, _ = a.Update(weightedCountsLoadedMsg{counts: map[string]library.PlaySortStats{"t1": {Plays: 1}}})
	if a.filteredLen() != 2 {
		t.Fatalf("after reload with t1 played, k:0 matched %d tracks, want 2", a.filteredLen())
	}
}
