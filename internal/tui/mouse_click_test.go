package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func clickTestTracks(n int) []library.Track {
	tracks := make([]library.Track, n)
	for i := range tracks {
		tracks[i] = library.Track{
			ID:       "t" + string(rune('a'+i)),
			Path:     "/m/" + string(rune('a'+i)) + ".mp3",
			Title:    "Track " + string(rune('A'+i)),
			Artist:   "Artist " + string(rune('A'+i)),
			Album:    "Album",
			Duration: time.Duration(i+1) * time.Second,
		}
	}
	return tracks
}

func clickTestApp(n int) *App {
	a := testApp(clickTestTracks(n)...)
	a.W, a.H = 100, 20
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.mqPlRow = NewMarquee("", marqueeSep)
	return a
}

func click(a *App, x, y int) {
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
}

// surfacePoint maps a recorded hit region to a cell inside the body row that
// is `visibleOffset` rows below the first visible row.
func surfacePoint(a *App, visibleOffset int) (int, int) {
	h := a.frameHit
	if !h.valid {
		return -1, -1
	}
	return (h.x0 + h.x1) / 2, h.rowTop + visibleOffset
}

func firstRowY(a *App) int {
	// Layout: top pad 0 + tab bar 1 + panel border top 1 + header rows 2.
	return topPad + tabBarH + 1 + 2
}

func TestMouseClickLocalTrackRow(t *testing.T) {
	a := clickTestApp(20)
	_ = a.View()
	if a.frameHit.kind != hitLocalTracks {
		t.Fatalf("hit kind = %v, want local tracks", a.frameHit.kind)
	}
	// Click the third visible row: Y = first row + 2 → logical row 2.
	click(a, 5, firstRowY(a)+2)
	if a.cursorPos != 2 {
		t.Fatalf("cursorPos = %d, want 2", a.cursorPos)
	}
	// Header row and divider are ignored.
	click(a, 5, firstRowY(a)-1)
	click(a, 5, firstRowY(a)-2)
	// Outside the panel columns (right panel) is ignored.
	click(a, a.W-1, firstRowY(a)+4)
	if a.cursorPos != 2 {
		t.Fatalf("cursorPos changed after chrome click: %d", a.cursorPos)
	}
}

func TestMouseClickLocalTrackRowScrolledWindow(t *testing.T) {
	a := clickTestApp(40)
	a.W, a.H = 100, 14
	a.cursorPos = 20
	_ = a.View()
	if !a.frameHit.valid {
		t.Fatal("hit region not recorded")
	}
	// The first visible row is centered around the cursor.
	wantStart := a.frameHit.start
	if wantStart == 0 {
		t.Fatalf("expected a scrolled window, start = 0")
	}
	click(a, 5, a.frameHit.rowTop+1)
	if a.cursorPos != wantStart+1 {
		t.Fatalf("cursorPos = %d, want %d (start %d)", a.cursorPos, wantStart+1, wantStart)
	}
	// Click past the last visible data row (status bar) does nothing.
	lastY := a.frameHit.rowEnd - 1
	click(a, 5, lastY)
	if a.cursorPos != wantStart+(a.frameHit.rowEnd-1-a.frameHit.rowTop) {
		t.Fatalf("cursorPos = %d after last-row click", a.cursorPos)
	}
	// Empty area below the rows inside the panel border is ignored too.
	a.cursorPos = 0
	_ = a.View()
	click(a, 5, a.frameHit.rowTop+200)
	if a.cursorPos != 0 || a.frameHit.kind != hitLocalTracks {
		t.Fatalf("far click should be ignored, cursor=%d", a.cursorPos)
	}
}

func TestMouseClickPlaylistListAndTracks(t *testing.T) {
	a := clickTestApp(10)
	a.playlists = []store.Playlist{
		{ID: "p1", Name: "One", TrackCount: 2},
		{ID: "p2", Name: "Two", TrackCount: 1},
		{ID: "p3", Name: "Three", TrackCount: 4},
	}
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.listCursor = 0
	_ = a.View()
	if a.frameHit.kind != hitPlaylistList {
		t.Fatalf("hit kind = %v, want playlist list", a.frameHit.kind)
	}
	click(a, 5, firstRowY(a)+2)
	if a.listCursor != 2 {
		t.Fatalf("listCursor = %d, want 2", a.listCursor)
	}
	// Playlist tracks share the track-list engine.
	a.depth = playlistDepthTracks
	a.listCursor = 0
	a.plTracks = a.tracks[:4]
	a.trackCursor = 0
	a.plFiltered = nil
	_ = a.View()
	if a.frameHit.kind != hitPlaylistTracks {
		t.Fatalf("hit kind = %v, want playlist tracks", a.frameHit.kind)
	}
	click(a, 5, firstRowY(a)+3)
	if a.trackCursor != 3 {
		t.Fatalf("trackCursor = %d, want 3", a.trackCursor)
	}
}

func TestMouseClickGroupList(t *testing.T) {
	a := clickTestApp(6)
	a.tracks[0].Album = "Alpha"
	a.tracks[1].Album = "Alpha"
	a.tracks[2].Album = "Beta"
	a.tracks[3].Album = "Beta"
	a.tracks[4].Album = "Gamma"
	a.tracks[5].Album = "Delta"
	a.view = libraryViewAlbums
	a.groupsDirty = true
	a.groupCursor = 0
	_ = a.View()
	if a.frameHit.kind != hitLocalGroups {
		t.Fatalf("hit kind = %v, want local groups", a.frameHit.kind)
	}
	click(a, 5, firstRowY(a)+1)
	if a.groupCursor != 1 {
		t.Fatalf("groupCursor = %d, want 1", a.groupCursor)
	}
}

func TestMouseClickAddTracksPanel(t *testing.T) {
	a := clickTestApp(5)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix", TrackCount: 1}}
	a.plTracks = []library.Track{a.tracks[0]}
	a.addingTracks = true
	a.addResults = []int{0, 1, 2, 3, 4}
	a.addCursor = 0
	_ = a.View()
	if a.frameHit.kind != hitAddTracks {
		t.Fatalf("hit kind = %v, want add tracks", a.frameHit.kind)
	}
	// Add panel header rows: title + divider + input + footer + divider = 5.
	y := topPad + tabBarH + 1 + 5
	click(a, 5, y+2)
	if a.addCursor != 2 {
		t.Fatalf("addCursor = %d, want 2", a.addCursor)
	}
	// Click on the input/footer rows is ignored.
	click(a, 5, y-1)
	if a.addCursor != 2 {
		t.Fatalf("addCursor changed after header click: %d", a.addCursor)
	}
}

func TestMouseClickQueueOverlayRowsAndFooter(t *testing.T) {
	a := clickTestApp(5)
	a.ids = []string{"ta", "tb", "tc", "td", "te"}
	a.activeOvl = overlayQueue
	a.cursor = 0
	_ = a.View()
	if a.frameHit.kind != hitOverlayQueue {
		t.Fatalf("hit kind = %v, want queue overlay", a.frameHit.kind)
	}
	// Click row 3 (zero-based 2) inside the overlay body.
	x, y := surfacePoint(a, 2)
	click(a, x, y)
	if a.cursor != 2 {
		t.Fatalf("queue cursor = %d, want 2", a.cursor)
	}
	if a.activeOvl != overlayQueue {
		t.Fatalf("overlay changed to %v, want queue", a.activeOvl)
	}
	// Footer hint row below the body is ignored.
	click(a, x, a.frameHit.rowEnd+1)
	if a.cursor != 2 {
		t.Fatalf("queue cursor changed after footer click: %d", a.cursor)
	}
	// Click outside the box horizontally is ignored.
	click(a, 0, y)
	if a.cursor != 2 {
		t.Fatalf("queue cursor changed after outside click: %d", a.cursor)
	}
}

func TestMouseClickQueueOverlayTitleRowsWithSearch(t *testing.T) {
	a := clickTestApp(5)
	a.ids = []string{"ta", "tb", "tc", "td", "te"}
	a.activeOvl = overlayQueueSearch
	a.searchInput.SetValue("")
	a.cursor = 0
	_ = a.View()
	if !a.frameHit.valid {
		t.Fatal("hit region not recorded in queue search")
	}
	x, y := surfacePoint(a, 1)
	click(a, x, y)
	if a.cursor != 1 {
		t.Fatalf("queue cursor = %d, want 1", a.cursor)
	}
	// Title/input/footer/divider rows above the body are ignored.
	a.cursor = 0
	a.activeOvl = overlayQueueSearch
	_ = a.View()
	x, y = surfacePoint(a, 0)
	click(a, x, y-1)
	click(a, x, y-2)
	click(a, x, y-3)
	click(a, x, y-4)
	if a.cursor != 0 {
		t.Fatalf("queue cursor changed after title click: %d", a.cursor)
	}
}

func TestMouseClickOverlayScrolled(t *testing.T) {
	a := clickTestApp(30)
	a.ids = make([]string, 30)
	for i := range a.ids {
		a.ids[i] = clickTestTracks(30)[i].ID
	}
	a.activeOvl = overlayQueue
	a.ovlScrollRow = 5
	a.cursor = 10
	_ = a.View()
	h := a.frameHit
	if !h.valid || h.start != 5 {
		t.Fatalf("hit region = %+v, want start 5", h)
	}
	click(a, (h.x0+h.x1)/2, h.rowTop)
	if a.cursor != 5 {
		t.Fatalf("queue cursor = %d, want 5", a.cursor)
	}
}

func TestMouseClickRecentTopPlayedAndDuplicatesOverlays(t *testing.T) {
	a := clickTestApp(5)
	a.recentTracks = a.tracks
	a.recentCursor = 0
	a.activeOvl = overlayRecent
	_ = a.View()
	if a.frameHit.kind != hitOverlayRecent {
		t.Fatalf("hit kind = %v, want recent", a.frameHit.kind)
	}
	x, y := surfacePoint(a, 3)
	click(a, x, y)
	if a.recentCursor != 3 {
		t.Fatalf("recentCursor = %d, want 3", a.recentCursor)
	}

	a.tpEntries = []store.PlayStatEntry{
		{Track: a.tracks[0], PlayCount: 5},
		{Track: a.tracks[1], PlayCount: 4},
		{Track: a.tracks[2], PlayCount: 3},
	}
	a.tpCursor = 0
	a.activeOvl = overlayTopPlayed
	_ = a.View()
	if a.frameHit.kind != hitOverlayTopPlayed {
		t.Fatalf("hit kind = %v, want top played", a.frameHit.kind)
	}
	x, y = surfacePoint(a, 1)
	click(a, x, y)
	if a.tpCursor != 1 {
		t.Fatalf("tpCursor = %d, want 1", a.tpCursor)
	}

	a.dupGroups = []library.DuplicateGroup{
		{Tracks: []library.Track{a.tracks[0], a.tracks[1]}, BestIndex: 0},
		{Tracks: []library.Track{a.tracks[2], a.tracks[3]}, BestIndex: 0},
	}
	a.dupCursor = 0
	a.activeOvl = overlayDuplicates
	_ = a.View()
	if a.frameHit.kind != hitOverlayDuplicates {
		t.Fatalf("hit kind = %v, want duplicates", a.frameHit.kind)
	}
	x, y = surfacePoint(a, 1)
	click(a, x, y)
	if a.dupCursor != 1 {
		t.Fatalf("dupCursor = %d, want 1", a.dupCursor)
	}
}

func TestMouseClickListeningStatsOverlay(t *testing.T) {
	a := clickTestApp(4)
	a.H = 30 // tall enough that the "Top artists" heading row is visible
	busy := "2026-01-01"
	a.lsStats = store.ListeningStats{
		TotalPlays:      9,
		TotalDurationMs: 60000,
		BusiestDay:      &busy,
		Days:            []store.ListeningStatsDay{{Date: "2026-01-01", Plays: 9, DurationMs: 60000}},
		TopTracks: []store.ListeningStatsTopTrack{
			{ID: a.tracks[0].ID, Title: a.tracks[0].Title, Plays: 5},
			{ID: a.tracks[1].ID, Title: a.tracks[1].Title, Plays: 4},
		},
		TopArtists: []store.ListeningStatsTopArtist{{Artist: "Artist A", Plays: 5}},
	}
	a.lsCursor = 0
	a.activeOvl = overlayListeningStats
	_ = a.View()
	if a.frameHit.kind != hitOverlayListeningStats {
		t.Fatalf("hit kind = %v, want listening stats", a.frameHit.kind)
	}
	headerRows := a.listeningStatsHeaderRows()
	if headerRows < 7 {
		t.Fatalf("headerRows = %d, want >= 7", headerRows)
	}
	// Second top track is body row headerRows + 1 → lsCursor 1.
	x, y := surfacePoint(a, headerRows+1)
	click(a, x, y)
	if a.lsCursor != 1 {
		t.Fatalf("lsCursor = %d, want 1", a.lsCursor)
	}
	// Summary rows above the selectable list are ignored.
	click(a, x, a.frameHit.rowTop)
	if a.lsCursor != 1 {
		t.Fatalf("lsCursor changed after summary click: %d", a.lsCursor)
	}
	// Section heading ("Top artists") is not selectable.
	headingRow := headerRows + 2 // after both top tracks: heading
	click(a, x, a.frameHit.rowTop+headingRow)
	if a.lsCursor != 1 {
		t.Fatalf("lsCursor changed after heading click: %d", a.lsCursor)
	}
}

func TestMouseClickIgnoresNonLeftAndRelease(t *testing.T) {
	a := clickTestApp(10)
	_ = a.View()
	x, y := surfacePoint(a, 2)
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonRight, Action: tea.MouseActionPress})
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonNone, Action: tea.MouseActionMotion})
	a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonMiddle, Action: tea.MouseActionPress})
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d after non-left events, want 0", a.cursorPos)
	}
}

func TestMouseClickDoesNothingWithoutRenderedSurface(t *testing.T) {
	// Settings overlay has no selectable rows.
	a := clickTestApp(10)
	a.activeOvl = overlaySettings
	a.W, a.H = 80, 24
	_ = a.View()
	click(a, 10, 8)
	if a.cursorPos != 0 {
		t.Fatalf("cursorPos = %d, want 0", a.cursorPos)
	}
	// Before any render, the hit region is empty.
	a2 := clickTestApp(10)
	click(a2, 5, firstRowY(a2))
	if a2.cursorPos != 0 {
		t.Fatalf("cursorPos = %d before render, want 0", a2.cursorPos)
	}
}

func TestMouseClickSelectsRenderedHighlightedRow(t *testing.T) {
	a := clickTestApp(8)
	a.W, a.H = 100, 30
	_ = a.View()
	click(a, 5, firstRowY(a)+4)
	// Rendering again reflects the moved cursor; the clicked row must now be
	// inside the selected-row highlight (no errors and stable hit region).
	out := a.View()
	if a.cursorPos != 4 {
		t.Fatalf("cursorPos = %d, want 4", a.cursorPos)
	}
	if !strings.Contains(out, "Track E") {
		t.Fatalf("render missing clicked track")
	}
	if a.frameHit.start != 0 {
		t.Fatalf("hit start = %d, want 0", a.frameHit.start)
	}
}
