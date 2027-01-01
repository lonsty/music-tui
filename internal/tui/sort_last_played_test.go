package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestCycleToLastPlayedSortsByLastPlayed(t *testing.T) {
	a := sortTestApp()
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano()
	a.playCounts = map[string]library.PlaySortStats{
		"t1": {Plays: 1, LastPlayed: base},
		"t2": {Plays: 5, LastPlayed: base + int64(time.Hour)},
	}
	a.sortOrder = library.SortRating
	cmd := a.cycleSortOrder()
	if a.sortOrder != library.SortLastPlayed {
		t.Fatalf("sortOrder = %v, want SortLastPlayed", a.sortOrder)
	}
	// t2 (newest) first, t1 (older) then, never-played t3 last.
	if got := strings.Join(localIDs(a), ","); got != "t2,t1,t3" {
		t.Fatalf("order = %s, want t2,t1,t3", got)
	}
	if !strings.Contains(a.statusMsg, T("sort_last_played")) {
		t.Fatalf("status = %q, want last-played label", a.statusMsg)
	}
	if cmd == nil {
		t.Fatal("cycling to last_played should kick off a stats load")
	}
	if !a.needsPlayCounts() {
		t.Fatal("needsPlayCounts = false for last_played sort")
	}
	// Reversed: oldest played first, never-played stays last.
	a.toggleSortDesc()
	if got := strings.Join(localIDs(a), ","); got != "t1,t2,t3" {
		t.Fatalf("desc order = %s, want t1,t2,t3", got)
	}
	if got := sortOrderLabel(library.SortLastPlayed); got == "" || got == "sort_last_played" {
		t.Fatalf("sortOrderLabel(SortLastPlayed) = %q", got)
	}
}
