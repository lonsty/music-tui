package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func sortChipPoint(a *App, action ActionID) (int, int, bool) {
	for _, h := range a.frameSortHits {
		if h.action == action {
			return (h.x0 + h.x1) / 2, h.y, true
		}
	}
	return 0, 0, false
}

func rightClick(a *App, x, y int) {
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonRight, Action: tea.MouseActionPress})
}

func sortChipClickApp(t *testing.T) *App {
	t.Helper()
	sortChipTestSetup(t)
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "Blue", Artist: "Miles", Album: "Kind", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Autumn", Artist: "Cannon", Album: "Else", FileFormat: "MP3"},
	)
	a.W, a.H = 110, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.sortOrder = library.SortTitle
	a.applyFilter()
	return a
}

func TestSortChipClickLocalTrackList(t *testing.T) {
	a := sortChipClickApp(t)
	_ = a.View()
	x, y, ok := sortChipPoint(a, actionCycleSort)
	if !ok {
		t.Fatalf("no local sort chip hit: %+v", a.frameSortHits)
	}
	click(a, x, y)
	if a.sortOrder != library.NextSortOrder(library.SortTitle) || a.sortDesc {
		t.Fatalf("after click sort=%v desc=%v", a.sortOrder, a.sortDesc)
	}
	// Right click on the chip toggles the descending direction.
	_ = a.View()
	x, y, ok = sortChipPoint(a, actionCycleSort)
	if !ok {
		t.Fatalf("no local sort chip hit after cycle")
	}
	rightClick(a, x, y)
	if !a.sortDesc {
		t.Fatalf("right click did not enable descending")
	}
	rightClick(a, x, y)
	if a.sortDesc {
		t.Fatalf("second right click did not disable descending")
	}
	// Clicking the title text left of the chip does nothing.
	_ = a.View()
	before := a.sortOrder
	click(a, 3, y)
	if a.sortOrder != before {
		t.Fatalf("title text click changed sort to %v", a.sortOrder)
	}
}

func TestSortChipClickLocalTrackListPersists(t *testing.T) {
	a, st := newRecentTestApp(t)
	a.W, a.H = 110, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.sortOrder = library.SortTitle
	a.applyFilter()
	_ = a.View()
	x, y, ok := sortChipPoint(a, actionCycleSort)
	if !ok {
		t.Fatalf("no local sort chip hit in stored app: %+v", a.frameSortHits)
	}
	click(a, x, y)
	want := library.NextSortOrder(library.SortTitle)
	got, err := st.GetSetting(store.KeySortOrder)
	if err != nil || got != library.SortOrderKey(want) {
		t.Fatalf("persisted sort_order = %q err=%v, want %q", got, err, library.SortOrderKey(want))
	}
}

func TestSortChipClickPlaylistLevels(t *testing.T) {
	sortChipTestSetup(t)
	// Playlist track level.
	a := newPlaylistSearchApp()
	a.W, a.H = 110, 30
	a.plSortOrder = library.SortYear
	_ = a.View()
	x, y, ok := sortChipPoint(a, actionPlaylistSort)
	if !ok {
		t.Fatalf("no playlist sort chip hit: %+v", a.frameSortHits)
	}
	click(a, x, y)
	if a.plSortOrder != library.NextSortOrder(library.SortYear) || a.plSortDesc {
		t.Fatalf("playlist sort after click = %v desc=%v", a.plSortOrder, a.plSortDesc)
	}
	_ = a.View()
	x, y, ok = sortChipPoint(a, actionPlaylistSort)
	if !ok {
		t.Fatal("no playlist sort chip hit after cycle")
	}
	rightClick(a, x, y)
	if !a.plSortDesc {
		t.Fatal("playlist right click did not enable descending")
	}
	// Playlist list level.
	b := newPlaylistListSearchApp()
	b.W, b.H = 110, 30
	b.plListSort = playlistListSortName
	_ = b.View()
	x, y, ok = sortChipPoint(b, actionPlaylistListSort)
	if !ok {
		t.Fatalf("no playlist-list sort chip hit: %+v", b.frameSortHits)
	}
	click(b, x, y)
	if b.plListSort != playlistListSortTracks || b.plListSortDesc {
		t.Fatalf("playlist list sort after click = %v desc=%v", b.plListSort, b.plListSortDesc)
	}
}

func TestSortChipClickOverlays(t *testing.T) {
	sortChipTestSetup(t)
	base := clickTestApp(4)
	base.W, base.H = 110, 32

	// Queue overlay.
	a := *base
	a.activeOvl = overlayQueue
	a.ids = []string{"ta", "tb", "tc"}
	a.queueSortOrder = library.SortTitle
	_ = a.View()
	x, y, ok := sortChipPoint(&a, actionQueueSort)
	if !ok {
		t.Fatalf("no queue sort chip hit: %+v", a.frameSortHits)
	}
	click(&a, x, y)
	if a.queueSortOrder != library.NextSortOrder(library.SortTitle) {
		t.Fatalf("queue sort after click = %v", a.queueSortOrder)
	}
	rightClick(&a, x, y)
	if !a.queueSortDesc {
		t.Fatal("queue right click did not toggle descending")
	}

	// Recent overlay.
	r := *base
	r.activeOvl = overlayRecent
	r.recentTracks = r.tracks
	r.recentSort = recentSortTitle
	_ = r.View()
	x, y, ok = sortChipPoint(&r, actionReplaySort)
	if !ok {
		t.Fatalf("no recent sort chip hit: %+v", r.frameSortHits)
	}
	click(&r, x, y)
	if r.recentSort != recentSortArtist {
		t.Fatalf("recent sort after click = %v", r.recentSort)
	}
	rightClick(&r, x, y)
	if !r.recentSortDesc {
		t.Fatal("recent right click did not toggle descending")
	}

	// Top-played overlay.
	tp := *base
	tp.activeOvl = overlayTopPlayed
	tp.tpEntries = []store.PlayStatEntry{{Track: tp.tracks[0], PlayCount: 5}, {Track: tp.tracks[1], PlayCount: 4}}
	tp.tpSort = topPlayedSortTitle
	_ = tp.View()
	x, y, ok = sortChipPoint(&tp, actionTopPlayedSort)
	if !ok {
		t.Fatalf("no top-played sort chip hit: %+v", tp.frameSortHits)
	}
	click(&tp, x, y)
	if tp.tpSort != topPlayedSortArtist {
		t.Fatalf("top-played sort after click = %v", tp.tpSort)
	}

	// Duplicates overlay.
	d := *base
	d.activeOvl = overlayDuplicates
	d.dupGroups = []library.DuplicateGroup{{Tracks: []library.Track{d.tracks[0], d.tracks[1]}, BestIndex: 0}}
	d.dupOrder = nil
	d.dupFiltered = nil
	d.dupSort = duplicatesSortCount
	_ = d.View()
	x, y, ok = sortChipPoint(&d, actionDuplicatesSort)
	if !ok {
		t.Fatalf("no duplicates sort chip hit: %+v", d.frameSortHits)
	}
	click(&d, x, y)
	if d.dupSort != duplicatesSortQuality {
		t.Fatalf("duplicates sort after click = %v", d.dupSort)
	}

	// Add-to-playlist overlay.
	p, _ := addToPlaylistSearchApp(t)
	p.W, p.H = 110, 30
	p.ovlSortOrder = playlistListSortName
	_ = p.View()
	x, y, ok = sortChipPoint(p, actionPlaylistListSort)
	if !ok {
		t.Fatalf("no add-overlay sort chip hit: %+v", p.frameSortHits)
	}
	click(p, x, y)
	if p.ovlSortOrder != playlistListSortTracks || p.ovlSortDesc {
		t.Fatalf("add overlay sort after click = %v desc=%v", p.ovlSortOrder, p.ovlSortDesc)
	}
}

func TestSortChipClickIgnoresHiddenAndChrome(t *testing.T) {
	a := sortChipClickApp(t)
	_ = a.View()
	if _, _, ok := sortChipPoint(a, actionCycleSort); !ok {
		t.Fatal("expected local sort chip hit")
	}
	// Overlay open: the list chip is not rendered and its recorded hit is gone.
	origHits := len(a.frameSortHits)
	before := a.sortOrder
	a.activeOvl = overlayQueue
	_ = a.View()
	for _, h := range a.frameSortHits {
		if h.action == actionCycleSort {
			t.Fatalf("local sort chip recorded while overlay open: %+v", h)
		}
	}
	a.activeOvl = overlayNone
	_ = a.View()
	if len(a.frameSortHits) != origHits {
		t.Fatalf("sort chip hits = %d after closing overlay, want %d", len(a.frameSortHits), origHits)
	}
	x, y, _ := sortChipPoint(a, actionCycleSort)
	// Search input mode replaces the header and hides the chip.
	a.activeOvl = overlaySearch
	a.searchInput.SetValue("t")
	a.applyFilter()
	_ = a.View()
	if _, _, ok := sortChipPoint(a, actionCycleSort); ok {
		t.Fatal("sort chip hit recorded in search mode")
	}
	click(a, x, y)
	if a.sortOrder != before {
		t.Fatalf("search-mode click changed sort to %v", a.sortOrder)
	}
	// Close search and force a chip-less (default) sort; no hit is recorded.
	a.activeOvl = overlayNone
	a.searchInput.Blur()
	a.searchInput.SetValue("")
	a.sortOrder = library.SortArtistAlbum
	a.sortDesc = false
	a.applyFilter()
	_ = a.View()
	if _, _, ok := sortChipPoint(a, actionCycleSort); ok {
		t.Fatal("sort chip hit recorded for default sort")
	}
	// Clicks on the border column and tab-bar row beside the chip do nothing.
	a.sortOrder = library.SortTitle
	a.applyFilter()
	_ = a.View()
	x, y, ok := sortChipPoint(a, actionCycleSort)
	if !ok {
		t.Fatal("expected local sort chip hit after restoring title sort")
	}
	rightClick(a, 0, y)
	if a.sortDesc {
		t.Fatal("right click on border column toggled descending")
	}
	rightClick(a, x, y-1)
	if a.sortDesc {
		t.Fatal("right click on tab bar row toggled descending")
	}
}

func TestSortChipClickRightClickOnDataRowIgnored(t *testing.T) {
	a := sortChipClickApp(t)
	_ = a.View()
	x, y := surfacePoint(a, 1)
	rightClick(a, x, y)
	if a.cursorPos != 0 || a.sortDesc || a.sortOrder != library.SortTitle {
		t.Fatalf("right click on data row changed state: cursor=%d sort=%v desc=%v", a.cursorPos, a.sortOrder, a.sortDesc)
	}
}

func TestSortChipClickNarrowHeaderClip(t *testing.T) {
	a := sortChipClickApp(t)
	// Very narrow terminal: chip either omitted or clipped to visible width.
	a.W = 18
	_ = a.View()
	if len(a.frameSortHits) > 0 {
		h := a.frameSortHits[0]
		if h.x1 >= a.W || h.x0 < 0 || h.x1 < h.x0 {
			t.Fatalf("clipped sort hit out of bounds: %+v width=%d", h, a.W)
		}
	}
}

func TestSortChipClickDescActionMapping(t *testing.T) {
	cases := map[ActionID]ActionID{
		actionCycleSort:        actionCycleSortDesc,
		actionPlaylistSort:     actionPlaylistSortDesc,
		actionPlaylistListSort: actionPlaylistListSortDesc,
		actionQueueSort:        actionQueueSortDesc,
		actionReplaySort:       actionReplaySortDesc,
		actionTopPlayedSort:    actionTopPlayedSortDesc,
		actionDuplicatesSort:   actionDuplicatesSortDesc,
		actionFavoritesOnly:    actionFavoritesOnly,
	}
	for in, want := range cases {
		if got := sortChipDescAction(in); got != want {
			t.Errorf("sortChipDescAction(%s) = %s, want %s", in, got, want)
		}
	}
}
