package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// hitKind identifies the list or overlay surface whose visible data-row
// rectangle was recorded by the last render.
type hitKind int

const (
	hitNone hitKind = iota
	hitLocalTracks
	hitLocalGroups
	hitPlaylistList
	hitPlaylistTracks
	hitAddTracks
	hitOverlayQueue
	hitOverlayRecent
	hitOverlayTopPlayed
	hitOverlayDuplicates
	hitOverlayListeningStats
)

// hitRegion describes the rectangle of visible data rows of the focused
// surface, in terminal cell coordinates.  It is recorded by the renderer that
// drew the surface so left-click hit testing uses exactly the same geometry
// as what is on screen (headers, borders, scroll offsets and centring).
type hitRegion struct {
	valid  bool
	kind   hitKind
	x0     int // first inner content column (inclusive)
	x1     int // last inner content column (inclusive)
	rowTop int // terminal Y of the first visible data row
	rowEnd int // terminal Y just past the last visible data row (exclusive)
	start  int // logical row index of the first visible data row
	total  int // logical number of data rows (0 = empty state)
}

// setHitRegion records the visible data-row rectangle for the current frame.
func (a *App) setHitRegion(kind hitKind, x0, x1, rowTop, start, visible, total int) {
	if visible <= 0 || total <= 0 || x0 > x1 {
		a.frameHit = hitRegion{}
		return
	}
	a.frameHit = hitRegion{
		valid:  true,
		kind:   kind,
		x0:     x0,
		x1:     x1,
		rowTop: rowTop,
		rowEnd: rowTop + visible,
		start:  start,
		total:  total,
	}
}

// overlayHitKind maps the active overlay to its hit surface kind.  Overlays
// without selectable rows return hitNone.
func (a *App) overlayHitKind() hitKind {
	switch a.activeOvl {
	case overlayQueue, overlayQueueSearch:
		return hitOverlayQueue
	case overlayRecent, overlayRecentSearch:
		return hitOverlayRecent
	case overlayTopPlayed, overlayTopPlayedSearch:
		return hitOverlayTopPlayed
	case overlayDuplicates, overlayDuplicatesSearch:
		return hitOverlayDuplicates
	case overlayListeningStats, overlayListeningStatsSearch:
		return hitOverlayListeningStats
	}
	return hitNone
}

// handleLeftClick moves the cursor to the data row under (x, y) when the last
// frame's recorded hit region covers the point.  Clicks on chrome (headers,
// dividers, footers, borders) or outside the focused surface are ignored.
func (a *App) handleLeftClick(x, y int) {
	h := a.frameHit
	if !h.valid || h.kind == hitNone {
		return
	}
	if x < h.x0 || x > h.x1 || y < h.rowTop || y >= h.rowEnd {
		return
	}
	row := h.start + (y - h.rowTop)
	if row < 0 || row >= h.total {
		return
	}
	switch h.kind {
	case hitLocalTracks:
		a.cursorPos = row
		a.syncRowMarquee()
	case hitLocalGroups:
		a.groupCursor = row
	case hitPlaylistList:
		a.listCursor = row
		a.syncPlaylistRowMarquee()
	case hitPlaylistTracks:
		a.trackCursor = row
		a.syncPlaylistTrackMarquee()
	case hitAddTracks:
		a.addCursor = row
	case hitOverlayQueue:
		a.cursor = row
		a.keepQueueCursorVisible()
	case hitOverlayRecent:
		a.recentCursor = row
		a.keepRecentCursorVisible()
	case hitOverlayTopPlayed:
		a.tpCursor = row
		a.keepTopPlayedCursorVisible()
	case hitOverlayDuplicates:
		a.dupCursor = row
		a.keepDuplicatesCursorVisible()
	case hitOverlayListeningStats:
		if c, ok := a.listeningStatsSelectableForBodyRow(row); ok {
			a.lsCursor = c
			a.keepListeningStatsCursorVisible()
		}
	}
}

// listeningStatsSelectableForBodyRow maps a logical overlay body row to the
// selectable cursor index lsCursor.  Summary lines, section headings and the
// top-tracks heading are not selectable (ok is false).  It mirrors
// renderListeningStatsOverlay's row layout.
func (a *App) listeningStatsSelectableForBodyRow(bodyRow int) (int, bool) {
	if a.lsStats.TotalPlays == 0 {
		return 0, false
	}
	header := a.listeningStatsHeaderRows()
	if bodyRow < header {
		return 0, false
	}
	p := bodyRow - header
	base := 0
	nTracks := len(a.lsStats.TopTracks)
	if p < nTracks {
		return p, true
	}
	p -= nTracks
	base += nTracks
	section := func(n int) (int, bool, bool) {
		if n == 0 {
			return 0, false, false
		}
		if p == 0 {
			return 0, false, true // heading row
		}
		p--
		if p < n {
			return base + p, true, true
		}
		p -= n
		base += n
		return 0, false, false
	}
	if n := len(a.lsStats.TopArtists); n > 0 {
		c, ok, done := section(n)
		if ok || done {
			return c, ok
		}
	}
	if n := len(a.lsStats.TopAlbums); n > 0 {
		c, ok, done := section(n)
		if ok || done {
			return c, ok
		}
	}
	if n := len(a.lsStats.TopGenres); n > 0 {
		c, ok, _ := section(n)
		return c, ok
	}
	return 0, false
}

// handleMouse translates mouse events: wheel down/up become repeated
// navigation steps in the active scope, and a left-button press selects the
// data row under the pointer.  Release, right/middle buttons and motion are
// ignored.
func (a *App) handleMouse(msg tea.MouseMsg) tea.Cmd {
	switch msg.Button {
	case tea.MouseButtonWheelDown:
		return a.mouseScroll("j", wheelScrollLines)
	case tea.MouseButtonWheelUp:
		return a.mouseScroll("k", wheelScrollLines)
	case tea.MouseButtonLeft:
		if msg.Action == tea.MouseActionPress {
			a.handleLeftClick(msg.X, msg.Y)
		}
		return nil
	default:
		return nil
	}
}
