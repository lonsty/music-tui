package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func TestSortOrderLabelPlays(t *testing.T) {
	if got := sortOrderLabel(library.SortPlayCount); got == "" || got == "sort_plays" {
		t.Fatalf("sortOrderLabel(SortPlayCount) = %q", got)
	}
	if got := library.NextSortOrder(library.SortGenre); got != library.SortPlayCount {
		t.Fatalf("NextSortOrder(SortGenre) = %v, want SortPlayCount", got)
	}
}

func TestCycleToPlayCountSortsByPlayCounts(t *testing.T) {
	a := sortTestApp()
	a.playCounts = map[string]library.PlaySortStats{"t1": {Plays: 2}, "t2": {Plays: 7}}
	a.sortOrder = library.SortGenre
	cmd := a.cycleSortOrder()
	if a.sortOrder != library.SortPlayCount {
		t.Fatalf("sortOrder = %v, want SortPlayCount", a.sortOrder)
	}
	// t2 (7), t1 (2), t3 (unplayed, last).
	if got := strings.Join(localIDs(a), ","); got != "t2,t1,t3" {
		t.Fatalf("order = %s, want t2,t1,t3", got)
	}
	if !strings.Contains(a.statusMsg, T("sort_plays")) {
		t.Fatalf("status = %q, want plays label", a.statusMsg)
	}
	if cmd == nil {
		t.Fatal("cycling to plays should kick off a play-count load")
	}
	// A fresh snapshot re-sorts and clears removed counts.
	// The command returns the weightedCountsLoadedMsg from the store; on a
	// test app without a store it is empty, then a snapshot with t1=9 and t2
	// dropped to 0 arrives.
	_, _ = a.Update(cmd())
	_, _ = a.Update(weightedCountsLoadedMsg{counts: map[string]library.PlaySortStats{"t1": {Plays: 9}}})
	// t1 now has 9; t2 is unplayed and sorts last together with t3 in default
	// artist order (A before B).
	if got := strings.Join(localIDs(a), ","); got != "t1,t2,t3" {
		t.Fatalf("after reload order = %s, want t1,t2,t3", got)
	}
	if _, stale := a.playCounts["t2"]; stale {
		t.Fatal("stale play count t2 should be dropped by the fresh snapshot")
	}
}

func TestPlayCountSortDescKeepsUnplayedLast(t *testing.T) {
	a := sortTestApp()
	a.playCounts = map[string]library.PlaySortStats{"t1": {Plays: 2}, "t2": {Plays: 7}}
	a.sortOrder = library.SortPlayCount
	a.toggleSortDesc()
	// Reversed: t1 (2) before t2 (7); unplayed t3 stays last.
	if got := strings.Join(localIDs(a), ","); got != "t1,t2,t3" {
		t.Fatalf("desc order = %s, want t1,t2,t3", got)
	}
	if !strings.Contains(a.statusMsg, T("sort_desc_suffix")) {
		t.Fatalf("status = %q, want desc suffix", a.statusMsg)
	}
	cmd := a.toggleSortDescCmd()
	if cmd != nil {
		t.Fatal("cached play counts should not trigger a reload")
	}
}

func TestPlayCountsDirtyReloadsWhenNeeded(t *testing.T) {
	a := sortTestApp()
	a.playMode = playModeWeighted
	_, cmd := a.Update(playCountsDirtyMsg{})
	if cmd == nil {
		t.Fatal("weighted mode should reload play counts after a recorded play")
	}
	b := sortTestApp()
	b.playMode = playModeSequential
	if _, cmd := b.Update(playCountsDirtyMsg{}); cmd != nil {
		t.Fatal("sequential mode without plays sort should not reload counts")
	}
	c := sortTestApp()
	c.sortOrder = library.SortPlayCount
	if _, cmd := c.Update(playCountsDirtyMsg{}); cmd == nil {
		t.Fatal("plays sort should reload play counts after a recorded play")
	}
}

func TestResyncPlayCountsKeepsCursorTrack(t *testing.T) {
	a := sortTestApp()
	a.sortOrder = library.SortPlayCount
	a.cursorPos = 0 // t2 (apple, artist A)
	prev := a.cursorTrack().ID
	a.playCounts = map[string]library.PlaySortStats{"t1": {Plays: 5}}
	a.resyncPlayCountsOrder()
	if a.cursorTrack().ID != prev {
		t.Fatalf("cursor moved from %s to %s", prev, a.cursorTrack().ID)
	}
	if a.cursorPos != 1 || a.filteredTrack(0).ID != "t1" || a.filteredTrack(1).ID != prev {
		t.Fatalf("cursor=%d list=%v, want cursor on %s at index 1", a.cursorPos, localIDs(a), prev)
	}
	_ = time.Now
}
