package tui

import (
	"strings"
	"time"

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
	hitFullscreenLyrics
	hitMiniLyrics
	hitOverlayAddList
	hitOverlaySettings
)

// tabBarHit records the terminal row and inclusive column range of one
// rendered tab-bar segment so left clicks on a tab label switch tabs.
type tabBarHit struct {
	tab tabID
	x0  int
	x1  int
}

// lyricsHitRel is the panel-relative geometry of visible lyric lines inside
// the mini lyrics panel being built.
type lyricsHitRel struct {
	valid    bool
	relTop   int // inner-content row (0-based) of the first lyric row
	visible  int // number of lyric rows visible
	total    int // total rows in the lyric list
	innerW   int // inner content width
	innerH   int // inner content height used for vertical centring
	totalRow int // total inner-content rows before vertical centring
}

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

// seekBarHit describes the terminal rectangle of the playback progress bar of
// the most recent frame.  The bar lives in the player panel (mini player, mini
// lyrics or fullscreen player), so it is tracked separately from the data-row
// hit region and checked first on a left click.
type seekBarHit struct {
	valid bool
	x0    int // first terminal column of the bar (inclusive)
	x1    int // last terminal column of the bar (inclusive)
	y     int // terminal row of the bar
}

// footerChipSpan is one clickable key-hint chip of an overlay footer row,
// recorded in columns relative to the start of the rendered footer string.
type footerChipSpan struct {
	action ActionID
	x0, x1 int // inclusive relative display columns
}

// footerChipRel is a rendered overlay footer row together with the clickable
// spans of its chips.  The renderer that draws the footer queues it pending;
// the overlay box renderer converts the spans to terminal of the centred box.
type footerChipRel struct {
	raw   string
	plain string // ANSI-stripped raw text for row matching
	chips []footerChipSpan
	used  bool
}

// footerChipHit is one clickable overlay footer chip in terminal cell
// coordinates for the most recent frame.
type footerChipHit struct {
	action ActionID
	x0, x1 int // inclusive terminal columns
	y      int // terminal row
}

// statusChipHit is one clickable status-bar badge in terminal cell
// coordinates for the most recent frame.
type statusChipHit struct {
	action ActionID
	x0, x1 int // inclusive terminal columns
	y      int // terminal row
}

// sortChipHit is one clickable sort-field chip (list header or overlay title
// row) in terminal cell coordinates for the most recent frame.
type sortChipHit struct {
	action ActionID
	x0, x1 int // inclusive terminal columns
	y      int // terminal row
}

// sortChipRel is one sort-chip span in columns relative to the start of an
// overlay title row; converted to terminal coordinates by the overlay box.
type sortChipRel struct {
	action ActionID
	row    int // title row index in the titleRows slice
	x0, x1 int // inclusive relative display columns
}

// statusChipRecorder collects clickable badge spans while a status bar is
// written, tracking the relative column from the status line start.  The
// spans are published to frameStatusHits on the last terminal row once the
// status bar is complete.
type statusChipRecorder struct {
	a     *App
	relX  int
	spans []statusChipRel
}

// statusChipRel is one clickable status-bar badge in columns relative to the
// status-bar line start.
type statusChipRel struct {
	action ActionID
	x0, x1 int // inclusive relative columns
}

// record registers a badge occupying width columns starting at the given
// relative column.
func (r *statusChipRecorder) record(action ActionID, start, width int) {
	if action == "" || width <= 0 {
		return
	}
	r.spans = append(r.spans, statusChipRel{action: action, x0: start, x1: start + width - 1})
}

// publish converts the collected relative spans to terminal coordinates on
// the bottom status-bar row and appends them to frameStatusHits.
func (r *statusChipRecorder) publish() {
	if len(r.spans) == 0 || r.a.H <= 0 || r.a.W <= 0 {
		return
	}
	y := r.a.H - 1
	for _, sp := range r.spans {
		x0, x1 := sp.x0, sp.x1
		if x0 < 0 {
			x0 = 0
		}
		if x1 >= r.a.W {
			x1 = r.a.W - 1
		}
		if x1 < x0 {
			continue
		}
		r.a.frameStatusHits = append(r.a.frameStatusHits, statusChipHit{action: sp.action, x0: x0, x1: x1, y: y})
	}
}

// sortChipDescAction returns the descending-toggle action equivalent to a
// sort-chip click action, or the action itself when it has no counterpart.
func sortChipDescAction(action ActionID) ActionID {
	switch action {
	case actionCycleSort:
		return actionCycleSortDesc
	case actionPlaylistSort:
		return actionPlaylistSortDesc
	case actionPlaylistListSort:
		return actionPlaylistListSortDesc
	case actionQueueSort:
		return actionQueueSortDesc
	case actionReplaySort:
		return actionReplaySortDesc
	case actionTopPlayedSort:
		return actionTopPlayedSortDesc
	case actionDuplicatesSort:
		return actionDuplicatesSortDesc
	}
	return action
}

// handleSortChipClick runs the action of the sort chip under (x, y): left
// clicks run the field-cycle action, right clicks its descending toggle.  The
// action goes through the same global-then-scope dispatch as a keyboard press
// in the top scope.
func (a *App) handleSortChipClick(x, y int, primary bool) (tea.Cmd, bool) {
	for _, h := range a.frameSortHits {
		if y != h.y || x < h.x0 || x > h.x1 {
			continue
		}
		action := h.action
		if !primary {
			action = sortChipDescAction(action)
		}
		msg := tea.KeyMsg{}
		if cmd, handled := a.globalAction(action, msg); handled {
			return cmd, true
		}
		return a.dispatchAction(action, msg), true
	}
	return nil, false
}

// recordOverlaySortChip queues a sort-chip span for overlay title row `row`,
// given its inclusive display columns relative to the start of that row.
func (a *App) recordOverlaySortChip(action ActionID, row, x0, x1 int) {
	if action == "" || x1 < x0 || row < 0 {
		return
	}
	a.sortChipRel = append(a.sortChipRel, sortChipRel{action: action, row: row, x0: x0, x1: x1})
}

// recordFooterChipHit appends one terminal-coordinate footer chip hit.
func (a *App) recordFooterChipHit(action ActionID, x0, x1, y int) {
	if action == "" || x1 < x0 || y < 0 {
		return
	}
	a.frameFooterHits = append(a.frameFooterHits, footerChipHit{action: action, x0: x0, x1: x1, y: y})
}

// footerChipAction resolves the action a clicked footer chip runs.  Purely
// illustrative chips (the help/info scroll hint and close-key hint) map to
// the equivalent concrete action; every registry footer chip runs its own
// action through the same keyboard dispatch path.
func footerChipAction(action ActionID) ActionID {
	switch action {
	case actionOverlayScroll:
		return actionNavDown
	case actionHelpClose, actionInfoClose:
		return actionCancel
	}
	return action
}

// handleFooterChipClick runs the action of the footer chip under (x, y), when
// the most recent frame recorded one.  The action goes through the same
// global-then-scope dispatch as a keyboard press in the active scope.
func (a *App) handleFooterChipClick(x, y int) (tea.Cmd, bool) {
	for _, h := range a.frameFooterHits {
		if y != h.y || x < h.x0 || x > h.x1 {
			continue
		}
		action := footerChipAction(h.action)
		msg := tea.KeyMsg{}
		if cmd, handled := a.globalAction(action, msg); handled {
			return cmd, true
		}
		scopes := a.activeScopes()
		if len(scopes) == 0 {
			return nil, true
		}
		if isInputScope(scopes[0]) {
			if a.activeOvl == overlaySettingsSearch {
				return a.handleSettingsSearchAction(action, msg), true
			}
			return a.handleInputAction(action, msg, scopes[0]), true
		}
		return a.dispatchAction(action, msg), true
	}
	return nil, false
}

// resetLyricsHit clears the pending mini-lyrics hit geometry at the start of
// a panel build.
func (a *App) resetLyricsHit() { a.lyricsRel = lyricsHitRel{} }

// setLyricsHit records where the visible synced lyric rows of the mini lyrics
// panel sit relative to the panel inner content.
func (a *App) setLyricsHit(relTop, visible, total, innerW, innerH, totalRow int) {
	if visible <= 0 || total <= 0 || innerW <= 0 {
		a.lyricsRel = lyricsHitRel{}
		return
	}
	a.lyricsRel = lyricsHitRel{valid: true, relTop: relTop, visible: visible, total: total, innerW: innerW, innerH: innerH, totalRow: totalRow}
}

// commitLyricsHit converts the pending mini-lyrics geometry to terminal
// coordinates given the panel outer origin and publishes frameLyrics.
func (a *App) commitLyricsHit(panelLeft, panelTop int) {
	rel := a.lyricsRel
	if !rel.valid || a.W <= 0 || a.H <= 0 {
		return
	}
	topOffset := 0
	if gap := rel.innerH - rel.totalRow; gap > 0 {
		topOffset = gap - (gap+1)/2
	}
	rowTop := panelTop + 1 + topOffset + rel.relTop
	x0 := panelLeft + 1
	x1 := panelLeft + rel.innerW
	if rowTop < 0 || rowTop >= a.H || x0 < 0 || x1 >= a.W || x1 < x0 {
		return
	}
	centerIdx := a.activeIdx
	if a.browseCenterIdx >= 0 {
		centerIdx = a.browseCenterIdx
	}
	if centerIdx < 0 {
		centerIdx = -1
	}
	visible := rel.visible
	rowEnd := rowTop + visible
	if rowEnd > a.H {
		rowEnd = a.H
	}
	a.frameLyrics = hitRegion{
		valid:  true,
		kind:   hitMiniLyrics,
		x0:     x0,
		x1:     x1,
		rowTop: rowTop,
		rowEnd: rowEnd,
		start:  centerIdx - visible/2,
		total:  rel.total,
	}
}

// miniLyricsHitPoint maps the last frame's mini-lyrics rectangle to a lyric
// line index when (x, y) falls inside it.
func (a *App) miniLyricsHitPoint(x, y int) (int, bool) {
	h := a.frameLyrics
	if !h.valid || h.kind != hitMiniLyrics || x < h.x0 || x > h.x1 || y < h.rowTop || y >= h.rowEnd {
		return 0, false
	}
	row := h.start + (y - h.rowTop)
	if row < 0 || row >= h.total {
		return 0, false
	}
	return row, true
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
	case overlayAddToPlaylist, overlayAddToPlaylistSearch:
		if !a.overlayCreating {
			return hitOverlayAddList
		}
	case overlaySettings, overlaySettingsSearch:
		if !a.settingsEditing {
			return hitOverlaySettings
		}
	}
	return hitNone
}

// handleSeekBarClick seeks to the position corresponding to the clicked
// column when (x, y) falls inside the last frame's playback progress bar.
// The clicked column's centre maps linearly to a fraction of the bar width and
// thus to a fraction of the current track's duration; the play/pause state is
// preserved.  Returns nil and changes nothing when the point is outside the
// bar, the duration is unknown or no player is attached.
func (a *App) handleSeekBarClick(x, y int) tea.Cmd {
	s := a.frameSeek
	if !s.valid || a.player == nil || y != s.y || x < s.x0 || x > s.x1 {
		return nil
	}
	dur := a.player.Duration()
	if dur <= 0 {
		return nil
	}
	barW := s.x1 - s.x0 + 1
	rel := x - s.x0
	frac := (float64(rel) + 0.5) / float64(barW)
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	target := time.Duration(frac * float64(dur))
	if target < 0 {
		target = 0
	}
	if target > dur {
		target = dur
	}
	return a.cmdSeekTo(target)
}

// handleControlBarClick runs the action of the player control icon under
// (x, y), when the most recent frame recorded one.  The action goes through
// the shared global action handler; clicks on icons that have no global
// handler are consumed without effect.
func (a *App) handleControlBarClick(x, y int) (tea.Cmd, bool) {
	if a.activeOvl != overlayNone {
		return nil, false
	}
	for _, h := range a.frameControls {
		if y != h.y || x < h.x0 || x > h.x1 {
			continue
		}
		cmd, _ := a.globalAction(h.action, tea.KeyMsg{})
		return cmd, true
	}
	return nil, false
}

// handleStatusChipClick runs the action of the status-bar badge under
// (x, y), when the most recent frame recorded one.  Badges map to the same
// actions as their keyboard shortcuts through the shared global handler.
func (a *App) handleStatusChipClick(x, y int) (tea.Cmd, bool) {
	for _, h := range a.frameStatusHits {
		if y != h.y || x < h.x0 || x > h.x1 {
			continue
		}
		if cmd, handled := a.globalAction(h.action, tea.KeyMsg{}); handled {
			return cmd, true
		}
		return nil, true
	}
	return nil, false
}

// handleLeftClick runs the action of a footer chip, status-bar badge or
// player control icon under (x, y); otherwise it moves the cursor to the data
// row under (x, y) when the last frame's recorded hit region covers the
// point.  Clicks on chrome (headers, dividers, non-chip footers, borders) or
// outside the focused surface are ignored.  Returns a command when the click
// triggers playback or runs a command action.
func (a *App) handleLeftClick(x, y int) tea.Cmd {
	if cmd := a.handleSeekBarClick(x, y); cmd != nil {
		return cmd
	}
	if cmd, ok := a.handleControlBarClick(x, y); ok {
		return cmd
	}
	if a.activeOvl == overlayNone {
		if cmd, ok := a.handleTabBarClick(x, y); ok {
			return cmd
		}
		if line, ok := a.miniLyricsHitPoint(x, y); ok {
			return a.handleLyricLineClick(line)
		}
	}
	if cmd, ok := a.handleSortChipClick(x, y, true); ok {
		return cmd
	}
	if a.activeOvl != overlayNone {
		if cmd, ok := a.handleFooterChipClick(x, y); ok {
			return cmd
		}
	} else if cmd, ok := a.handleStatusChipClick(x, y); ok {
		return cmd
	}
	h := a.frameHit
	if !h.valid || h.kind == hitNone {
		return nil
	}
	if x < h.x0 || x > h.x1 || y < h.rowTop || y >= h.rowEnd {
		return nil
	}
	row := h.start + (y - h.rowTop)
	if row < 0 || row >= h.total {
		return nil
	}
	switch h.kind {
	case hitFullscreenLyrics:
		return a.handleLyricLineClick(row)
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
	case hitOverlayAddList:
		if row >= 0 && row < a.ovlPlaylistViewLen() {
			a.ovlPlCursor = row
			a.keepOvlCursorVisible()
		}
	case hitOverlaySettings:
		if f, ok := a.settingsFieldForBodyRow(row); ok {
			a.settingsActive = f
			if strings.TrimSpace(a.settingsQuery) == "" {
				a.ovlScrollRow = settingsFieldRows()[f]
			}
		}
	}
	return nil
}

// settingsFieldForBodyRow maps a logical settings-overlay body row to the
// settings field rendered on it.  Only selectable field rows resolve; section
// headers, blank rows and hint rows return ok=false.  With an active settings
// query the filtered layout renders a leading blank, a section header before
// each section change (and a blank between sections) and a trailing blank,
// mirroring renderSettingsOverlay.
func (a *App) settingsFieldForBodyRow(row int) (settingsField, bool) {
	if row < 0 {
		return 0, false
	}
	if strings.TrimSpace(a.settingsQuery) == "" {
		rows := settingsFieldRows()
		for f := settingsField(0); f < settingsFieldCount; f++ {
			if rows[f] == row {
				return f, true
			}
		}
		return 0, false
	}
	fields := a.settingsFilteredFields()
	if len(fields) == 0 {
		return 0, false
	}
	cur := 1 // body row 0 is the leading blank row
	lastSection := settingsRow(-1)
	for _, f := range fields {
		sec := settingsSectionForField(f)
		if sec != lastSection {
			if lastSection != settingsRow(-1) {
				cur++ // blank separator between sections
			}
			cur += 2 // section header row plus its trailing blank row
			lastSection = sec
		}
		if row == cur {
			return f, true
		}
		cur++
	}
	return 0, false
}

// settingsSectionForField returns the section header row rendered above the
// settings field f.
func settingsSectionForField(f settingsField) settingsRow {
	switch f {
	case settingsFieldMusicDir:
		return settingsRowSectionLib
	case settingsFieldChipOpts:
		return settingsRowSectionChip
	case settingsFieldLanguage:
		return settingsRowSectionLang
	case settingsFieldFormat:
		return settingsRowSectionFmt
	case settingsFieldIconSet, settingsFieldTheme:
		return settingsRowSectionIcon
	default:
		return settingsRowSectionUI
	}
}

// handleTabBarClick switches to the tab whose segment covers (x, y) in the
// normal view with no overlay open.  Clicking the active tab, blank fill to
// the right of the tabs, row 0 outside the recorded segments, fullscreen or an
// overlay returns ok=false and changes nothing.
func (a *App) handleTabBarClick(x, y int) (tea.Cmd, bool) {
	if a.activeOvl != overlayNone || a.currentView != viewNormal {
		return nil, false
	}
	if y != topPad {
		return nil, false
	}
	for i := 0; i < a.frameTabHitCount; i++ {
		h := a.frameTabHits[i]
		if x < h.x0 || x > h.x1 {
			continue
		}
		if h.tab == a.activeTab {
			return nil, true
		}
		return a.switchToTab(h.tab), true
	}
	return nil, false
}

// switchToTab switches directly to want using the same state transitions as
// the Tab-key cycle (restoring Local filters, handing the shared search input
// between tabs, clearing playlist filters on leave and loading playlists).
func (a *App) switchToTab(want tabID) tea.Cmd {
	for i := 0; i < int(tabCount); i++ {
		if a.activeTab == want {
			return nil
		}
		if cmd := a.switchTab(); cmd != nil {
			return cmd
		}
	}
	return nil
}

// handleLyricLineClick pins the fullscreen lyric browse cursor to line, or
// seeks playback to it when the line is already the pinned browse cursor.
func (a *App) handleLyricLineClick(line int) tea.Cmd {
	if !a.synced || line < 0 || line >= len(a.lines) {
		return nil
	}
	if a.browseCenterIdx == line {
		target := lyricSeekTarget(a.lines[line], a.offset)
		a.browseCenterIdx = -1
		a.browseTicks = 0
		a.browseExpired = false
		return a.cmdSeekAndResume(target)
	}
	a.browseCenterIdx = line
	a.browseTicks = 0
	a.browseExpired = false
	return nil
}

// lyricsHitRegionTop returns the terminal Y of the first lyric content row
// in the fullscreen lyrics panel and the visible row count.
func (a *App) lyricsHitRegion() (x0, x1, rowTop, visible int, ok bool) {
	if a.currentView != viewFullscreen || a.activeOvl != overlayNone || !a.fullLyricsVisible() {
		return 0, 0, 0, 0, false
	}
	if !a.synced || len(a.lines) == 0 || a.lyricsLoading {
		return 0, 0, 0, 0, false
	}
	innerH := a.fullBodyH()
	visible = innerH - 2
	if visible < 1 {
		visible = 1
	}
	left := a.fullPlayerOuterW()
	// Panel border takes one column on each side; the lyrics panel starts right
	// after the player panel.
	x0 = left + 1
	x1 = a.W - 2
	if x1 < x0 {
		return 0, 0, 0, 0, false
	}
	// topPad + top border + header line + divider line.
	rowTop = topPad + 1 + 2
	return x0, x1, rowTop, visible, true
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
			return a.handleLeftClick(msg.X, msg.Y)
		}
		return nil
	case tea.MouseButtonRight:
		if msg.Action == tea.MouseActionPress {
			if cmd, ok := a.handleSortChipClick(msg.X, msg.Y, false); ok {
				return cmd
			}
		}
		return nil
	default:
		return nil
	}
}
