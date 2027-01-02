package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestRecentOverlayAppendVisibleToQueue(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.ids = nil
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in recent overlay = %q ok=%v, want queue.append_visible", got, ok)
	}
	a.handleRecentKey(runeMsg("A"))
	// History newest first: t3 (Autumn Leaves), t2 (Blue Moon), t1 (Blue in Green).
	if got := strings.Join(a.ids, ","); got != "t3,t2,t1" {
		t.Fatalf("queue = %s, want t3,t2,t1", got)
	}
	if a.statusMsg != "Queued 3 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if raw, _ := st.GetSetting("queue_ids"); raw != `["t3","t2","t1"]` {
		t.Fatalf("persisted queue_ids = %q", raw)
	}
	if a.undoClear == nil {
		t.Fatal("append visible did not arm undo snapshot")
	}
	// Repeat is a no-op that keeps the snapshot and reports duplicate.
	before := append([]string(nil), a.undoClear.ids...)
	a.statusMsg = ""
	a.handleRecentKey(runeMsg("A"))
	if strings.Join(a.ids, ",") != "t3,t2,t1" || a.statusMsg != T("queue_duplicate") {
		t.Fatalf("repeat: queue=%v status=%q", a.ids, a.statusMsg)
	}
	if strings.Join(a.undoClear.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("undo snapshot overwritten: %v vs %v", a.undoClear.ids, before)
	}
	// Undo via the queue overlay restores the empty queue.
	a.activeOvl = overlayQueue
	if cmd := a.handleQueueKey(runeMsg("u")); cmd != nil {
		_ = cmd
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
}

func TestRecentOverlayAppendVisibleSkipsQueuedFilteredAndMissing(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	// Queue already has t2; history also references a removed track.
	a.ids = []string{"t2"}
	a.recentTracks = append(a.recentTracks, library.Track{ID: "ghost", Title: "Gone", Path: "/m/ghost.mp3"})
	a.activeOvl = overlayRecent
	a.searchInput.SetValue("blue")
	a.applyRecentFilter()
	// Visible after "blue": t2 (Blue Moon) and t1 (Blue in Green); the
	// ghost track does not match the query and stays hidden.
	a.handleRecentKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t2,t1" {
		t.Fatalf("queue = %s, want t2,t1", got)
	}
	if a.statusMsg != "Queued 1 tracks" {
		t.Fatalf("status = %q, want Queued 1 tracks (ids=%v visible=%v)", a.statusMsg, a.ids, a.rFiltered)
	}
	// Missing track in the visible list is skipped silently.
	b, _ := newRecentSearchApp(t)
	b.ids = nil
	b.recentTracks = []library.Track{
		{ID: "ghost", Title: "Gone", Path: "/m/ghost.mp3"},
		{ID: "t2", Title: "Blue Moon", Artist: "Miles Davis", Album: "Kind of Blue", FileFormat: "MP3"},
	}
	b.recentTimes = b.recentTimes[:2]
	b.activeOvl = overlayRecent
	b.rebuildRecentFiltered()
	b.handleRecentKey(runeMsg("A"))
	if got := strings.Join(b.ids, ","); got != "t2" {
		t.Fatalf("queue = %s, want t2 (ghost skipped)", got)
	}
}

func TestRecentOverlayAppendVisibleEmptyNoop(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.recentTracks = nil
	a.recentTimes = nil
	a.rFiltered = nil
	a.activeOvl = overlayRecent
	a.searchInput.SetValue("nomatch")
	a.applyRecentFilter()
	a.statusMsg = ""
	a.handleRecentKey(runeMsg("A"))
	if len(a.ids) != 0 || a.undoClear != nil || a.statusMsg != "" {
		t.Fatalf("empty append: queue=%v undo=%v status=%q", a.ids, a.undoClear, a.statusMsg)
	}
}

func TestTopPlayedOverlayAppendVisibleToQueue(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	a.ids = nil
	openTopPlayed(t, a)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in top played = %q ok=%v", got, ok)
	}
	// Default order: most plays first -> t1 (3), t2 (2), t3 (1).
	a.handleTopPlayedKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3" {
		t.Fatalf("queue = %s, want t1,t2,t3", got)
	}
	if a.statusMsg != "Queued 3 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// With t2 queued already, only t1 and t3 are added.
	b, _ := newTopPlayedApp(t)
	b.ids = []string{"t2"}
	openTopPlayed(t, b)
	b.handleTopPlayedKey(runeMsg("A"))
	if got := strings.Join(b.ids, ","); got != "t2,t1,t3" {
		t.Fatalf("queue = %s, want t2,t1,t3", got)
	}
	if b.statusMsg != "Queued 2 tracks" {
		t.Fatalf("status = %q", b.statusMsg)
	}
}

func TestDuplicatesOverlayAppendVisibleBestMembers(t *testing.T) {
	a := duplicatesSortApp(t)
	a.ids = nil
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in duplicates = %q ok=%v", got, ok)
	}
	// Identity order: Green (best g2 WAV), Red (best r1 first MP3), Blue (best b2 FLAC).
	a.handleDuplicatesKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "g2,r1,b2" {
		t.Fatalf("queue = %s, want g2,r1,b2", got)
	}
	if a.statusMsg != "Queued 3 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Favorites-only filter narrows the appended groups the same way w does.
	b := duplicatesSortApp(t)
	b.ids = nil
	b.favoriteSetReady = true
	b.favoriteSet = map[string]struct{}{"r1": {}}
	b.handleDuplicatesKey(runeMsg("F"))
	b.handleDuplicatesKey(runeMsg("A"))
	if got := strings.Join(b.ids, ","); got != "r1" {
		t.Fatalf("filtered queue = %s, want r1", got)
	}
}

func TestListeningStatsOverlayAppendVisibleToQueue(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	a.ids = nil
	openListeningStats(t, a)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in listening stats = %q ok=%v", got, ok)
	}
	a.handleListeningStatsKey(runeMsg("A"))
	// t1 has two plays, t2 one; t3 has none so it is not part of the stats tracks.
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("queue = %s, want t1,t2", got)
	}
	if a.statusMsg != "Queued 2 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Favorites-only narrows the appended set to t1's plays only.
	b, _ := newListeningStatsApp(t)
	b.ids = nil
	openListeningStats(t, b)
	b.favoriteSetReady = true
	b.favoriteSet = map[string]struct{}{"t1": {}}
	b.handleListeningStatsKey(runeMsg("F"))
	b.handleListeningStatsKey(runeMsg("A"))
	if got := strings.Join(b.ids, ","); got != "t1" {
		t.Fatalf("filtered queue = %s, want t1", got)
	}
}

func TestOverlayAppendVisibleSearchInputKeepsTyping(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.ids = nil
	a.openRecentSearch(t)
	a.handleSearchKey(runeMsg("A"))
	if a.searchInput.Value() != "A" {
		t.Fatalf("search input = %q, want A", a.searchInput.Value())
	}
	if len(a.ids) != 0 {
		t.Fatalf("typing A in search appended to queue: %v", a.ids)
	}
}
