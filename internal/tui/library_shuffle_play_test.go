package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func shuffleLibraryApp() *App {
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha", Artist: "Art", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Bravo", Artist: "Art", FileFormat: "MP3"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Charlie", Artist: "Art", FileFormat: "MP3"},
		{ID: "t4", Path: "/m/4.mp3", Title: "Delta", Artist: "Other", FileFormat: "MP3"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.shuffleIDs = []string{"stale"}
	return a
}

func TestLibraryShufflePlayShufflesVisibleAndPlays(t *testing.T) {
	a := shuffleLibraryApp()
	oldRand := playlistShuffleRand
	playlistShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { playlistShuffleRand = oldRand })

	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("S"), a); !ok || got != actionShufflePlay {
		t.Fatalf("local S resolved to %q ok=%v, want %s", got, ok, actionShufflePlay)
	}
	a.handleKey(runeMsg("S"))
	if a.shuffleIDs != nil {
		t.Fatalf("shuffleIDs not invalidated: %v", a.shuffleIDs)
	}
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0", a.cursorPos)
	}
	var ids []string
	for pos := 0; pos < a.filteredLen(); pos++ {
		ids = append(ids, a.filteredTrack(pos).ID)
	}
	// Fisher-Yates with r=0: [t1,t2,t3,t4] -> t2 stays, then t1,t3,t4
	// rotate; verify it is a permutation with the same set, not sorted order.
	if len(ids) != 4 || strings.Join(ids, ",") == "t1,t2,t3,t4" {
		t.Fatalf("order after shuffle = %v", ids)
	}
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if !seen["t1"] || !seen["t2"] || !seen["t3"] || !seen["t4"] {
		t.Fatalf("shuffle lost tracks: %v", ids)
	}
}

func TestLibraryShufflePlayRespectsSearchFilter(t *testing.T) {
	a := shuffleLibraryApp()
	oldRand := playlistShuffleRand
	playlistShuffleRand = func(n int) int { return 0 }
	t.Cleanup(func() { playlistShuffleRand = oldRand })
	a.searchInput.SetValue("-delta")
	a.applyFilter()
	if a.filteredLen() != 3 {
		t.Fatalf("filtered = %d, want 3", a.filteredLen())
	}
	a.handleKey(runeMsg("S"))
	if a.filteredLen() != 3 {
		t.Fatalf("filtered after shuffle = %d, want 3", a.filteredLen())
	}
	for pos := 0; pos < a.filteredLen(); pos++ {
		if id := a.filteredTrack(pos).ID; id == "t4" {
			t.Fatalf("filtered playlist leaked t4: %v", localIDs(a))
		}
	}
}

func TestLibraryShufflePlayEmptyNoop(t *testing.T) {
	a := shuffleLibraryApp()
	a.searchInput.SetValue("nomatchzzz")
	a.applyFilter()
	if a.filteredLen() != 0 {
		t.Fatalf("filtered = %d", a.filteredLen())
	}
	if cmd := a.handleKey(runeMsg("S")); cmd != nil {
		t.Fatal("empty visible list should not return a play command")
	}
	if a.currentTrack != nil {
		t.Fatal("empty visible list changed the current track")
	}
}

func TestLibraryShufflePlayKeymapScopes(t *testing.T) {
	// Playlist list S stays on playlist.shuffle_play.
	b := shuffleLibraryApp()
	b.activeTab = tabPlaylist
	b.depth = playlistDepthList
	if got, ok := registry.Resolve(b.activeScopes(), runeMsg("S"), b); !ok || got != actionPlaylistShufflePlay {
		t.Fatalf("playlist list S = %q ok=%v", got, ok)
	}
	// Group view S stays on library.shuffle_play_group.
	g := groupShuffleApp()
	if got, ok := registry.Resolve(g.activeScopes(), runeMsg("S"), g); !ok || got != actionShufflePlayGroup {
		t.Fatalf("group S = %q ok=%v", got, ok)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Shuffle play the visible list") && !strings.Contains(table, "随机播放当前显示列表") {
		t.Fatal("README key table missing library shuffle play")
	}
}
