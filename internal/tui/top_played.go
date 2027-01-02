package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Most-played overlay ──────────────────────────────────────────────────────

// topPlayedLoadedMsg carries the cumulative play statistics fetched from the
// store for the most-played overlay.
type topPlayedLoadedMsg struct {
	entries []store.PlayStatEntry
	err     error
}

// cmdLoadTopPlayed loads the top-played statistics from the store.
func (a *App) cmdLoadTopPlayed() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return topPlayedLoadedMsg{}
		}
		entries, err := a.st.TopPlayedTracks(0)
		if err != nil {
			return topPlayedLoadedMsg{err: err}
		}
		return topPlayedLoadedMsg{entries: entries}
	}
}

// cmdClearPlayStats deletes all cumulative play statistics.
func (a *App) cmdClearPlayStats() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return noopMsg{}
		}
		_ = a.st.ClearPlayStats()
		return playCountsDirtyMsg{}
	}
}

// cmdRemovePlayStats removes one track's cumulative play statistics.
func (a *App) cmdRemovePlayStats(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_ = a.st.RemovePlayStats(trackID)
		return playCountsDirtyMsg{}
	}
}

// cmdRestorePlayStats writes entries back into track_stats with their
// original counts and timestamps.  The overlay state is restored immediately
// by the caller; this command only persists.
func (a *App) cmdRestorePlayStats(entries []store.PlayStatEntry) tea.Cmd {
	copied := append([]store.PlayStatEntry(nil), entries...)
	return func() tea.Msg {
		if a.st == nil || len(copied) == 0 {
			return noopMsg{}
		}
		_ = a.st.RestorePlayStats(copied)
		return playCountsDirtyMsg{}
	}
}

// topPlayedUndoWindow is how long cleared play statistics can be restored.
const topPlayedUndoWindow = 5 * time.Second

// topPlayedIDs returns the track IDs currently loaded in the stats overlay.
func (a *App) topPlayedIDs() []string {
	ids := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		ids[i] = a.tpEntries[i].Track.ID
	}
	return ids
}

// undoTopPlayedRestore applies the pending clear snapshot if it is still
// valid (within the 5-second window and the stats are still empty).
func (a *App) undoTopPlayedRestore() tea.Cmd {
	undo := a.undoTopPlay
	if undo == nil || time.Now().After(undo.expiresAt) || !equalRecentIDs(a.topPlayedIDs(), undo.expected) {
		a.undoTopPlay = nil
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.undoTopPlay = nil
	if undo.kind == undoTopPlayedRemove {
		idx := undo.index
		if idx < 0 {
			idx = 0
		}
		if idx > len(a.tpEntries) {
			idx = len(a.tpEntries)
		}
		entries := make([]store.PlayStatEntry, 0, len(a.tpEntries)+len(undo.entries))
		entries = append(entries, a.tpEntries[:idx]...)
		entries = append(entries, undo.entries...)
		entries = append(entries, a.tpEntries[idx:]...)
		a.tpEntries = entries
		a.tpLoaded = true
		a.recomputeTopPlayedWindow()
		a.tpCursor = undo.cursor
		a.clampTopPlayedCursor()
		a.keepTopPlayedCursorVisible()
		a.statusMsg = fmt.Sprintf(T("undo_restored"), undo.title)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdRestorePlayStats(undo.entries)
	}
	a.tpEntries = append([]store.PlayStatEntry(nil), undo.entries...)
	a.tpLoaded = true
	a.recomputeTopPlayedWindow()
	a.tpCursor = undo.cursor
	a.clampTopPlayedCursor()
	a.keepTopPlayedCursorVisible()
	a.statusMsg = fmt.Sprintf(T("stats_restored"), len(a.tpEntries))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRestorePlayStats(undo.entries)
}

// topPlayedClock returns the current time for the overlay's day window;
// tests override it.
var topPlayedClock = time.Now

// topPlayedWindowContains reports whether the entry at real index i passes
// the active day window (entries without a last-played time never pass).
func topPlayedWindowContains(e store.PlayStatEntry, now time.Time, days int) bool {
	if days <= 0 {
		return true
	}
	if e.LastPlayedAt.IsZero() {
		return false
	}
	u := now.UTC()
	since := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	return !e.LastPlayedAt.UTC().Before(since)
}

// recomputeTopPlayedWindow rebuilds tpWindow for tpDays and then recomputes
// the active search filter without trying to keep the previously selected
// real row, which may have been removed.
func (a *App) recomputeTopPlayedWindow() {
	if a.tpDays <= 0 {
		a.tpWindow = nil
	} else {
		now := topPlayedClock()
		win := make([]int, 0, len(a.tpEntries))
		for i := range a.tpEntries {
			if topPlayedWindowContains(a.tpEntries[i], now, a.tpDays) {
				win = append(win, i)
			}
		}
		a.tpWindow = win
	}
	a.recomputeTopPlayedFilter()
}

// cycleTopPlayedWindow advances tpDays through the window presets and
// rebuilds the windowed view; cursor and scroll reset to the top.
func (a *App) cycleTopPlayedWindow() {
	a.tpDays = cycleWindowPreset(a.tpDays)
	a.saveSetting(store.KeyTopPlayedDays, windowDaysValue(a.tpDays))
	a.tpCursor = 0
	a.ovlScrollRow = 0
	a.recomputeTopPlayedWindow()
	a.tpCursor = 0
	a.ovlScrollRow = 0
	a.keepTopPlayedCursorVisible()
}

// topPlayedBaseIndices returns the real indices currently eligible for
// display before the search filter (windowed when active).
func (a *App) topPlayedBaseIndices() []int {
	if a.tpWindow != nil {
		return a.tpWindow
	}
	all := make([]int, len(a.tpEntries))
	for i := range all {
		all[i] = i
	}
	return all
}

// topPlayedDisplayedTracks returns the tracks visible in the most-played
// overlay after the day window and the active search filter, in display
// order.
func (a *App) topPlayedDisplayedTracks() []library.Track {
	out := make([]library.Track, 0, a.topPlayedViewLen())
	for pos := 0; pos < a.topPlayedViewLen(); pos++ {
		if idx := a.topPlayedIndexOf(pos); idx >= 0 {
			out = append(out, a.tpEntries[idx].Track)
		}
	}
	return out
}

// rebuildTopPlayedFiltered recomputes tpFiltered from the windowed base using
// the active search query and favorites-only filter, keeping the cursor on the
// previously selected real entry when it still passes.
func (a *App) rebuildTopPlayedFiltered() {
	if !a.topPlayedFilterVisible() {
		a.tpFiltered = nil
		a.clampTopPlayedCursor()
		return
	}
	prevReal := -1
	if a.tpFiltered != nil && a.tpCursor >= 0 && a.tpCursor < len(a.tpFiltered) {
		prevReal = a.tpFiltered[a.tpCursor]
	}
	base := a.topPlayedBaseIndices()
	var plan *library.TrackMatchPlan
	if a.tpQuery != "" {
		plan = compileTrackQuery(a.tpQuery)
	}
	idxs := make([]int, 0, len(base))
	for _, i := range base {
		if a.tpFavoritesOnly && !a.favoriteID(a.tpEntries[i].Track.ID) {
			continue
		}
		if a.tpQuery != "" && !a.planMatchesTrack(plan, a.tpEntries[i].Track) {
			continue
		}
		idxs = append(idxs, i)
	}
	a.tpFiltered = idxs
	a.tpCursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.tpCursor = i
				break
			}
		}
	}
	a.clampTopPlayedCursor()
}

// recomputeTopPlayedFilter rebuilds tpFiltered after the window or entries
// changed.
func (a *App) recomputeTopPlayedFilter() {
	a.rebuildTopPlayedFiltered()
}

// toggleTopPlayedFavoritesOnly flips the top-played overlay favorites-only
// filter, rebuilds the displayed rows and reports the state in the status bar.
func (a *App) toggleTopPlayedFavoritesOnly() {
	on := !a.tpFavoritesOnly
	a.tpFavoritesOnly = on
	a.saveSetting(store.KeyTopPlayedFavoritesOnly, sortDescValue(on))
	a.rebuildTopPlayedFiltered()
	a.keepTopPlayedCursorVisible()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// ── Filter ───────────────────────────────────────────────────────────────────

// topPlayedViewLen returns the number of rows shown in the top-played overlay
// (filtered count while a filter is active).
func (a *App) topPlayedViewLen() int {
	if a.tpFiltered != nil {
		return len(a.tpFiltered)
	}
	if a.tpWindow != nil {
		return len(a.tpWindow)
	}
	return len(a.tpEntries)
}

// topPlayedIndexOf maps a displayed row position to the real index in
// tpEntries.  Returns -1 when pos is out of range.
func (a *App) topPlayedIndexOf(pos int) int {
	if a.tpFiltered != nil {
		if pos < 0 || pos >= len(a.tpFiltered) {
			return -1
		}
		return a.tpFiltered[pos]
	}
	if a.tpWindow != nil {
		if pos < 0 || pos >= len(a.tpWindow) {
			return -1
		}
		return a.tpWindow[pos]
	}
	if pos < 0 || pos >= len(a.tpEntries) {
		return -1
	}
	return pos
}

// topPlayedAt returns the entry at displayed position pos.
func (a *App) topPlayedAt(pos int) store.PlayStatEntry {
	idx := a.topPlayedIndexOf(pos)
	if idx < 0 {
		return store.PlayStatEntry{}
	}
	return a.tpEntries[idx]
}

// topPlayedFilterVisible reports whether a top-played overlay filter is active.
func (a *App) topPlayedFilterVisible() bool {
	return a.tpQuery != "" || a.tpFavoritesOnly
}

// topPlayedSearchScope reports whether the shared search input currently
// drives the top-played overlay filter.
func (a *App) topPlayedSearchScope() bool {
	return a.activeOvl == overlayTopPlayedSearch
}

// applyTopPlayedFilter rebuilds tpFiltered from the shared search input and
// the favorites-only filter.
func (a *App) applyTopPlayedFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	a.ensurePlayCountsForQuery(raw)
	a.tpQuery = raw
	if !a.topPlayedFilterVisible() && a.tpFiltered == nil {
		return
	}
	keepIdx := -1
	if a.tpFiltered != nil && a.tpCursor >= 0 && a.tpCursor < len(a.tpFiltered) {
		keepIdx = a.tpFiltered[a.tpCursor]
	}
	a.rebuildTopPlayedFiltered()
	if !a.topPlayedFilterVisible() {
		if keepIdx >= 0 {
			a.tpCursor = keepIdx
		}
		a.clampTopPlayedCursor()
	}
}

// refreshTopPlayedFilter recomputes the active filter after stats or
// favorites changed.
func (a *App) refreshTopPlayedFilter() {
	a.rebuildTopPlayedFiltered()
}

// clearTopPlayedFilter clears the active top-played filter layer: the search
// query first (keeping favorites-only active), otherwise the favorites-only
// filter.  The cursor returns to the previously selected real entry.
func (a *App) clearTopPlayedFilter() {
	keepIdx := -1
	if a.tpFiltered != nil && a.tpCursor >= 0 && a.tpCursor < len(a.tpFiltered) {
		keepIdx = a.tpFiltered[a.tpCursor]
	}
	switch {
	case a.tpQuery != "":
		a.tpQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		if a.tpFavoritesOnly {
			a.tpFiltered = nil
			a.rebuildTopPlayedFiltered()
			a.tpCursorToReal(keepIdx)
			a.clampTopPlayedCursor()
			return
		}
		a.tpFiltered = nil
		if keepIdx >= 0 {
			a.tpCursor = keepIdx
		}
		a.clampTopPlayedCursor()
	case a.tpFavoritesOnly:
		a.tpFavoritesOnly = false
		a.saveSetting(store.KeyTopPlayedFavoritesOnly, sortDescValue(false))
		a.tpFiltered = nil
		if keepIdx >= 0 {
			a.tpCursor = keepIdx
		}
		a.clampTopPlayedCursor()
	}
}

// tpCursorToReal moves the cursor to the displayed row holding real index
// realIdx, or row 0 when it is not visible.
func (a *App) tpCursorToReal(realIdx int) {
	a.tpCursor = 0
	if realIdx < 0 {
		return
	}
	if a.tpFiltered != nil {
		for i, idx := range a.tpFiltered {
			if idx == realIdx {
				a.tpCursor = i
				return
			}
		}
		return
	}
	a.tpCursor = realIdx
}

// clampTopPlayedCursor keeps tpCursor inside the displayed range.
func (a *App) clampTopPlayedCursor() {
	n := a.topPlayedViewLen()
	if a.tpCursor >= n {
		a.tpCursor = n - 1
	}
	if a.tpCursor < 0 {
		a.tpCursor = 0
	}
}

// keepTopPlayedCursorVisible scrolls the overlay body so the cursor stays
// inside the visible rows.
func (a *App) keepTopPlayedCursorVisible() {
	a.scrollOverlayToCursor(a.tpCursor)
}

// handleTopPlayedKey is the test-facing entry point for the overlay.
func (a *App) handleTopPlayedKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayTopPlayed, scopeGlobal}, msg, a.handleTopPlayedAction)
}

// handleTopPlayedAction handles top-played overlay actions.
func (a *App) handleTopPlayedAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionTopPlayedClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearTopPlayedFilter()
		a.keepTopPlayedCursorVisible()
	case actionNavDown:
		if a.tpCursor < a.topPlayedViewLen()-1 {
			a.tpCursor++
			a.keepTopPlayedCursorVisible()
		}
	case actionNavUp:
		if a.tpCursor > 0 {
			a.tpCursor--
			a.keepTopPlayedCursorVisible()
		}
	case actionNavTop:
		a.tpCursor = 0
		a.keepTopPlayedCursorVisible()
	case actionNavBottom:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor = n - 1
			a.keepTopPlayedCursorVisible()
		}
	case actionNavPageDown:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor += a.overlayBodyAvail()
			if a.tpCursor >= n {
				a.tpCursor = n - 1
			}
			a.keepTopPlayedCursorVisible()
		}
	case actionNavPageUp:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor -= a.overlayBodyAvail()
			if a.tpCursor < 0 {
				a.tpCursor = 0
			}
			a.keepTopPlayedCursorVisible()
		}
	case actionQueueAppendVisible:
		a.appendVisibleTracksToQueue(a.topPlayedDisplayedTracks())
	case actionTopPlayedExport:
		return a.cmdExportTracks(T("top_played_title"), a.topPlayedDisplayedTracks())
	case actionTopPlayedSavePlaylist:
		return a.saveVisiblePlaylist(T("top_played_title"), a.topPlayedDisplayedTracks(), "top_played_empty")
	case actionTopPlayedCycleWindow:
		a.cycleTopPlayedWindow()
	case actionTopPlayedPlaySel:
		idx := a.topPlayedIndexOf(a.tpCursor)
		if idx < 0 {
			return nil
		}
		t := a.tpEntries[idx].Track
		a.closeOverlay()
		return a.cmdPlayTrackByID(t.ID)
	case actionQueueAppend, actionQueueInsert:
		idx := a.topPlayedIndexOf(a.tpCursor)
		if idx < 0 {
			return nil
		}
		t := a.tpEntries[idx].Track
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		a.enqueueTrackFeedback(t, action == actionQueueInsert)
	case actionAddToPlaylist:
		idx := a.topPlayedIndexOf(a.tpCursor)
		if idx < 0 {
			return nil
		}
		t := a.tpEntries[idx].Track
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{t.ID})
	case actionTopPlayedRemove:
		idx := a.topPlayedIndexOf(a.tpCursor)
		if idx < 0 {
			return nil
		}
		entry := a.tpEntries[idx]
		title := entry.Track.DisplayTitle()
		a.tpEntries = append(a.tpEntries[:idx], a.tpEntries[idx+1:]...)
		a.tpSortUndo = nil
		a.undoTopPlay = &undoTopPlayed{
			kind:      undoTopPlayedRemove,
			entries:   []store.PlayStatEntry{entry},
			index:     idx,
			title:     title,
			cursor:    a.tpCursor,
			expected:  a.topPlayedIDs(),
			expiresAt: time.Now().Add(topPlayedUndoWindow),
		}
		a.recomputeTopPlayedWindow()
		a.clampTopPlayedCursor()
		a.keepTopPlayedCursorVisible()
		a.statusMsg = fmt.Sprintf(T("stats_removed"), title)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdRemovePlayStats(entry.Track.ID)
	case actionTopPlayedClear:
		if len(a.tpEntries) == 0 {
			return nil
		}
		entries := append([]store.PlayStatEntry(nil), a.tpEntries...)
		savedCursor := a.tpCursor
		a.tpEntries = nil
		a.tpWindow = nil
		a.tpFiltered = nil
		a.tpQuery = ""
		a.tpFavoritesOnly = false
		a.saveSetting(store.KeyTopPlayedFavoritesOnly, sortDescValue(false))
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.tpCursor = 0
		a.ovlScrollRow = 0
		a.tpSortUndo = nil
		a.undoTopPlay = &undoTopPlayed{
			kind:      undoTopPlayedClear,
			entries:   entries,
			cursor:    savedCursor,
			expected:  nil,
			expiresAt: time.Now().Add(topPlayedUndoWindow),
		}
		a.statusMsg = T("stats_cleared")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdClearPlayStats()
	case actionTopPlayedUndoClear:
		if a.undoTopPlayedSort() {
			return nil
		}
		return a.undoTopPlayedRestore()
	case actionTopPlayedSort:
		a.handleTopPlayedSort()
	case actionTopPlayedSortDesc:
		a.toggleTopPlayedSortDesc()
	case actionFavoritesOnly:
		a.toggleTopPlayedFavoritesOnly()
	case actionJumpPlaying:
		a.jumpTopPlayedToPlaying()
	}
	return nil
}

// jumpTopPlayedToPlaying moves the top-played overlay cursor to the currently
// playing track (through an active filter when present).
func (a *App) jumpTopPlayedToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.topPlayedViewLen(); pos++ {
		idx := a.topPlayedIndexOf(pos)
		if idx >= 0 && idx < len(a.tpEntries) && a.tpEntries[idx].Track.ID == id {
			a.tpCursor = pos
			a.keepTopPlayedCursorVisible()
			return
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// topPlayedCursorTrack returns the track under the overlay cursor when it
// still exists in the library, or nil.  Used by likeTarget.
func (a *App) topPlayedCursorTrack() *library.Track {
	idx := a.topPlayedIndexOf(a.tpCursor)
	if idx < 0 {
		return nil
	}
	t := a.tpEntries[idx].Track
	if a.findTrackByID(t.ID) == nil {
		return nil
	}
	return &t
}

// handleTopPlayedSearchAction routes actions resolved in the overlay's search
// input.
func (a *App) handleTopPlayedSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.handleTopPlayedAction(actionTopPlayedPlaySel, msg)
	case actionSearchCancel:
		a.activeOvl = overlayTopPlayed
		a.clearTopPlayedFilter()
		a.keepTopPlayedCursorVisible()
		return nil
	case actionQueueAppend, actionQueueInsert:
		return a.handleTopPlayedAction(action, msg)
	case actionNavDown:
		if a.tpCursor < a.topPlayedViewLen()-1 {
			a.tpCursor++
			a.keepTopPlayedCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.tpCursor > 0 {
			a.tpCursor--
			a.keepTopPlayedCursorVisible()
		}
		return nil
	case actionNavTop:
		a.tpCursor = 0
		a.keepTopPlayedCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor = n - 1
			a.keepTopPlayedCursorVisible()
		}
		return nil
	case actionNavPageDown:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor += a.overlayBodyAvail()
			if a.tpCursor >= n {
				a.tpCursor = n - 1
			}
			a.keepTopPlayedCursorVisible()
		}
		return nil
	case actionNavPageUp:
		if n := a.topPlayedViewLen(); n > 0 {
			a.tpCursor -= a.overlayBodyAvail()
			if a.tpCursor < 0 {
				a.tpCursor = 0
			}
			a.keepTopPlayedCursorVisible()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// formatTopPlayedCount renders the right-side stats cell for one entry:
// the play count with an "x" suffix and, when available, the relative last
// played time.  Zero times omit the time part.
func formatTopPlayedCount(count int, lastPlayed, now time.Time, _ Lang) (countLabel, timeLabel string) {
	countLabel = fmt.Sprintf("%dx", count)
	if !lastPlayed.IsZero() {
		timeLabel = formatRelativePlayedAt(lastPlayed, now, ActiveLang())
	}
	return countLabel, timeLabel
}
