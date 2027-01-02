package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func groupAppendTestApp(t *testing.T) *App {
	t.Helper()
	a := groupPlayTestApp()
	a.groupCursor = 0
	return a
}

func TestGroupViewAppendVisibleAlbums(t *testing.T) {
	a := groupAppendTestApp(t)
	scopes := []Scope{scopeGroup, scopeLocalGroups, scopeGlobal}
	if got, ok := registry.Resolve(scopes, runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in group view = %q ok=%v, want queue.append_visible", got, ok)
	}
	// Album groups in display order: Alpha (t1, t2), Beta artist B (t3),
	// Beta artist A (t4).
	a.handleGroupKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3,t4" {
		t.Fatalf("queue = %s, want t1,t2,t3,t4", got)
	}
	if a.statusMsg != "Queued 4 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.undoClear == nil {
		t.Fatal("append visible did not arm undo snapshot")
	}
	// Repeat is a no-op keeping the snapshot.
	before := append([]string(nil), a.undoClear.ids...)
	a.statusMsg = ""
	a.handleGroupKey(runeMsg("A"))
	if a.statusMsg != T("queue_duplicate") {
		t.Fatalf("repeat status = %q, want duplicate", a.statusMsg)
	}
	if strings.Join(a.undoClear.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("undo snapshot overwritten: %v vs %v", a.undoClear.ids, before)
	}
	// Undo restores the empty queue.
	a.activeOvl = overlayQueue
	if cmd := a.handleQueueKey(runeMsg("u")); cmd != nil {
		_ = cmd
	}
	if len(a.ids) != 0 {
		t.Fatalf("queue after undo = %v, want empty", a.ids)
	}
}

func TestGroupViewAppendVisibleArtistsAndGenres(t *testing.T) {
	tracks := []library.Track{
		{ID: "a1", Path: "/m/a1.mp3", Title: "One", Artist: "Miles", Album: "Kind", Genre: "Jazz"},
		{ID: "a2", Path: "/m/a2.mp3", Title: "Two", Artist: "Bill", Album: "Mood", Genre: "Jazz"},
		{ID: "a3", Path: "/m/a3.mp3", Title: "Three", Artist: "Miles", Album: "Sketches", Genre: "Blues"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30

	// Artists view: Miles (a1, a3) then Bill (a2) in library order.
	a.view = libraryViewArtists
	a.rebuildGroups()
	a.ids = nil
	a.handleGroupKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "a1,a3,a2" {
		t.Fatalf("artists queue = %s, want a1,a3,a2", got)
	}

	// Genres view: Jazz (a1, a2) then Blues (a3) in library order.
	a.view = libraryViewGenres
	a.rebuildGroups()
	a.ids = nil
	a.handleGroupKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "a1,a2,a3" {
		t.Fatalf("genres queue = %s, want a1,a2,a3", got)
	}
}

func TestGroupViewAppendVisibleSkipsQueuedAndTamperedIDs(t *testing.T) {
	a := groupAppendTestApp(t)
	a.ids = []string{"t1"}
	// Corrupt one group ID and inject empty/duplicate IDs to exercise the
	// guards in the collector.
	a.albumGroups[0].IDs = []string{"t1", "", "ghost", "t2", "t2"}
	a.handleGroupKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2,t3,t4" {
		t.Fatalf("queue = %s, want t1,t2,t3,t4", got)
	}
	if a.statusMsg != "Queued 3 tracks" {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestGroupViewAppendVisibleRespectsFiltersAndWindow(t *testing.T) {
	a := groupAppendTestApp(t)
	// Favorites-only: only the group holding favorite t3 stays visible.
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t3": {}}
	a.setFavoritesOnly(true, false)
	a.rebuildGroups()
	a.ids = nil
	a.handleGroupKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t3" {
		t.Fatalf("favorites queue = %s, want t3", got)
	}

	// No visible groups: silent no-op.
	b := groupAppendTestApp(t)
	b.addedWindowDays = 7
	// No track has AddedAt set, so every group is filtered out.
	b.rebuildGroups()
	if len(b.activeGroups()) != 0 {
		t.Fatalf("expected no visible groups, got %d", len(b.activeGroups()))
	}
	b.ids = []string{"keep"}
	b.statusMsg = ""
	b.handleGroupKey(runeMsg("A"))
	if strings.Join(b.ids, ",") != "keep" || b.statusMsg != "" || b.undoClear != nil {
		t.Fatalf("empty groups noop failed: ids=%v status=%q undo=%v", b.ids, b.statusMsg, b.undoClear)
	}
}

func TestGroupViewAppendVisibleDrilldownStillResolvesA(t *testing.T) {
	a := groupAppendTestApp(t)
	// Drill into album Alpha: the Local track list scope resolves A too.
	a.handleGroupKey(runeMsg("enter"))
	if a.drilldown == nil {
		t.Fatal("drilldown not entered")
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("A"), a); !ok || got != actionQueueAppendVisible {
		t.Fatalf("A in drilldown = %q ok=%v, want queue.append_visible", got, ok)
	}
	a.ids = nil
	a.handleKey(runeMsg("A"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("drilldown queue = %s, want t1,t2", got)
	}
}
