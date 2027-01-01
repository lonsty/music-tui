package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Recently played overlay ──────────────────────────────────────────────────

// recentLoadedMsg carries the recent-play history fetched from the store.
type recentLoadedMsg struct {
	tracks []library.Track
	times  []time.Time
	err    error
}

// cmdLoadRecent loads the recently-played history from the store.
func (a *App) cmdLoadRecent() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return recentLoadedMsg{}
		}
		entries, err := a.st.RecentTrackEntries(0)
		if err != nil {
			return recentLoadedMsg{err: err}
		}
		tracks := make([]library.Track, len(entries))
		times := make([]time.Time, len(entries))
		for i := range entries {
			tracks[i] = entries[i].Track
			times[i] = entries[i].PlayedAt
		}
		return recentLoadedMsg{tracks: tracks, times: times}
	}
}

// cmdRecordPlay records a successful play in the store.  It is dispatched as
// a fire-and-forget command from Update so the database write happens off the
// UI goroutine.
func (a *App) cmdRecordPlay(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_ = a.st.RecordPlay(trackID)
		return playCountsDirtyMsg{}
	}
}

// cmdRemovePlayHistory removes one track from the persisted play history.
func (a *App) cmdRemovePlayHistory(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return noopMsg{}
		}
		_ = a.st.RemovePlayHistory(trackID)
		return noopMsg{}
	}
}

// historyRestoredMsg reports a completed RestorePlayHistory write.
type historyRestoredMsg struct{}

// cmdRestorePlayHistory writes entries back into the store with their
// original timestamps.  The in-memory overlay state is updated immediately by
// the caller; this command only persists.
func (a *App) cmdRestorePlayHistory(entries []undoRecentEntry) tea.Cmd {
	copied := append([]undoRecentEntry(nil), entries...)
	return func() tea.Msg {
		if a.st == nil || len(copied) == 0 {
			return historyRestoredMsg{}
		}
		rows := make([]store.PlayHistoryEntry, len(copied))
		for i := range copied {
			rows[i] = store.PlayHistoryEntry{TrackID: copied[i].track.ID, PlayedAt: copied[i].playedAt}
		}
		_ = a.st.RestorePlayHistory(rows)
		return historyRestoredMsg{}
	}
}

// recentUndoWindow is how long a cleared or removed history can be restored.
const recentUndoWindow = 5 * time.Second

// recentIDs returns the track IDs currently shown in the history, in order.
func (a *App) recentIDs() []string {
	ids := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		ids[i] = a.recentTracks[i].ID
	}
	return ids
}

func equalRecentIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// undoRecentRestore applies the pending undo snapshot if it is still valid
// (within the 5-second window and the history is unchanged since the action).
func (a *App) undoRecentRestore() tea.Cmd {
	undo := a.undoRecent
	if undo == nil || time.Now().After(undo.expiresAt) || !equalRecentIDs(a.recentIDs(), undo.expected) {
		a.undoRecent = nil
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.undoRecent = nil
	if undo.kind == undoRecentClear {
		tracks := make([]library.Track, len(undo.entries))
		times := make([]time.Time, len(undo.entries))
		for i, e := range undo.entries {
			tracks[i] = e.track
			times[i] = e.playedAt
		}
		a.recentTracks = tracks
		a.recentTimes = times
		a.recomputeRecentWindow()
		a.recentCursor = undo.cursor
		a.clampRecentCursor()
		a.keepRecentCursorVisible()
		a.statusMsg = fmt.Sprintf(T("history_restored"), len(tracks))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdRestorePlayHistory(undo.entries)
	}
	// Remove undo: put the entry back at its original index.
	idx := undo.index
	if idx < 0 {
		idx = 0
	}
	if idx > len(a.recentTracks) {
		idx = len(a.recentTracks)
	}
	tracks := make([]library.Track, 0, len(a.recentTracks)+1)
	tracks = append(tracks, a.recentTracks[:idx]...)
	tracks = append(tracks, undo.entries[0].track)
	tracks = append(tracks, a.recentTracks[idx:]...)
	a.recentTracks = tracks
	times := make([]time.Time, 0, len(a.recentTimes)+1)
	if len(a.recentTimes) >= idx {
		times = append(times, a.recentTimes[:idx]...)
	} else {
		times = append(times, a.recentTimes...)
		for len(times) < idx {
			times = append(times, time.Time{})
		}
	}
	times = append(times, undo.entries[0].playedAt)
	if idx < len(a.recentTimes) {
		times = append(times, a.recentTimes[idx:]...)
	}
	a.recentTimes = times
	a.recomputeRecentWindow()
	a.recentCursor = undo.cursor
	a.clampRecentCursor()
	a.keepRecentCursorVisible()
	a.statusMsg = fmt.Sprintf(T("undo_restored"), undo.title)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return a.cmdRestorePlayHistory(undo.entries)
}

// historyClearedMsg reports a completed ClearHistory write.
type historyClearedMsg struct{}

// cmdClearHistory clears the persisted play history.
func (a *App) cmdClearHistory() tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return historyClearedMsg{}
		}
		_ = a.st.ClearHistory()
		return historyClearedMsg{}
	}
}

// ── Recent overlay filter ────────────────────────────────────────────────────

// recentClock returns the current time for the recent overlay's day window;
// tests override it.
var recentClock = time.Now

// recentViewLen returns the number of rows shown in the recent overlay
// (filtered count while a filter is active, else the day-windowed count).
func (a *App) recentViewLen() int {
	if a.rFiltered != nil {
		return len(a.rFiltered)
	}
	if a.recentWindow != nil {
		return len(a.recentWindow)
	}
	return len(a.recentTracks)
}

// recentIndexOf maps a displayed row position to the real index in
// recentTracks.  Returns -1 when pos is out of range.
func (a *App) recentIndexOf(pos int) int {
	if a.rFiltered != nil {
		if pos < 0 || pos >= len(a.rFiltered) {
			return -1
		}
		return a.rFiltered[pos]
	}
	if a.recentWindow != nil {
		if pos < 0 || pos >= len(a.recentWindow) {
			return -1
		}
		return a.recentWindow[pos]
	}
	if pos < 0 || pos >= len(a.recentTracks) {
		return -1
	}
	return pos
}

// recentDisplayedTracks returns the tracks visible in the recent overlay
// after the day window and the active search filter, in display order.
func (a *App) recentDisplayedTracks() []library.Track {
	out := make([]library.Track, 0, a.recentViewLen())
	for pos := 0; pos < a.recentViewLen(); pos++ {
		if idx := a.recentIndexOf(pos); idx >= 0 {
			out = append(out, a.recentTracks[idx])
		}
	}
	return out
}

// recentWindowEntries pairs recentTracks with their play times for the
// window filter.
func (a *App) recentWindowEntries() []store.RecentEntry {
	entries := make([]store.RecentEntry, len(a.recentTracks))
	for i := range a.recentTracks {
		entries[i].Track = a.recentTracks[i]
		if i < len(a.recentTimes) {
			entries[i].PlayedAt = a.recentTimes[i]
		}
	}
	return entries
}

// recomputeRecentWindow rebuilds recentWindow for recentDays, then
// refreshes the active filter on top of it.
func (a *App) recomputeRecentWindow() {
	if a.recentDays <= 0 {
		a.recentWindow = nil
	} else {
		entries := a.recentWindowEntries()
		filtered := store.FilterRecentDays(entries, recentClock(), a.recentDays)
		ids := make([]string, len(filtered))
		for i := range filtered {
			ids[i] = filtered[i].Track.ID + "\x00" + filtered[i].PlayedAt.UTC().Format(time.RFC3339Nano)
		}
		// Map the surviving entries back to their original positions; entries
		// keep relative order, so walk both slices together.
		win := make([]int, 0, len(filtered))
		si := 0
		for i := range entries {
			if si >= len(filtered) {
				break
			}
			e := entries[i]
			key := e.Track.ID + "\x00" + e.PlayedAt.UTC().Format(time.RFC3339Nano)
			if key == ids[si] {
				win = append(win, i)
				si++
			}
		}
		a.recentWindow = win
	}
	a.refreshRecentFilter()
}

// cycleRecentWindow advances recentDays through the window presets and
// rebuilds the windowed view; cursor and scroll reset to the top.
func (a *App) cycleRecentWindow() {
	a.recentDays = cycleWindowPreset(a.recentDays)
	a.saveSetting(store.KeyRecentDays, windowDaysValue(a.recentDays))
	a.recentCursor = 0
	a.ovlScrollRow = 0
	a.recomputeRecentWindow()
	a.recentCursor = 0
	a.ovlScrollRow = 0
	a.keepRecentCursorVisible()
}

// recentBaseIndices returns the real historical indices currently eligible
// for display before the search filter (windowed when active).
func (a *App) recentBaseIndices() []int {
	if a.recentWindow != nil {
		return a.recentWindow
	}
	all := make([]int, len(a.recentTracks))
	for i := range all {
		all[i] = i
	}
	return all
}

// recentTrackAt returns the track at displayed position pos.
func (a *App) recentTrackAt(pos int) library.Track {
	idx := a.recentIndexOf(pos)
	if idx < 0 {
		return library.Track{}
	}
	return a.recentTracks[idx]
}

// recentFilterVisible reports whether a recent-overlay filter is active.
func (a *App) recentFilterVisible() bool {
	return a.rQuery != "" || a.rFavoritesOnly
}

// recentSearchScope reports whether the shared search input currently drives
// the recent overlay filter.
func (a *App) recentSearchScope() bool {
	return a.activeOvl == overlayRecentSearch
}

// recentMatches reports whether the history track at real index idx matches
// the raw search query using the shared library search semantics (field
// prefixes and the default title / artist / album-artist / album match).
func (a *App) recentMatches(idx int, raw string) bool {
	if idx < 0 || idx >= len(a.recentTracks) {
		return false
	}
	return a.matchTrackQueryInStats(a.recentTracks[idx], raw)
}

// rebuildRecentFiltered recomputes rFiltered from the windowed base using the
// active search query and favorites-only filter, keeping the cursor on the
// previously selected real entry when it still passes.  When neither filter is
// active rFiltered is cleared.
func (a *App) rebuildRecentFiltered() {
	if !a.recentFilterVisible() {
		a.rFiltered = nil
		a.clampRecentCursor()
		return
	}
	prevReal := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		prevReal = a.rFiltered[a.recentCursor]
	}
	base := a.recentBaseIndices()
	idxs := make([]int, 0, len(base))
	for _, i := range base {
		if a.rFavoritesOnly && !a.favoriteID(a.recentTracks[i].ID) {
			continue
		}
		if a.rQuery != "" && !a.recentMatches(i, a.rQuery) {
			continue
		}
		idxs = append(idxs, i)
	}
	a.rFiltered = idxs
	a.recentCursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.recentCursor = i
				break
			}
		}
	}
	a.clampRecentCursor()
}

// recentCursorToReal moves the cursor to the displayed row holding real index
// realIdx, or row 0 when it is not visible.
func (a *App) recentCursorToReal(realIdx int) {
	a.recentCursor = 0
	if realIdx < 0 {
		return
	}
	if a.rFiltered != nil {
		for i, idx := range a.rFiltered {
			if idx == realIdx {
				a.recentCursor = i
				return
			}
		}
		return
	}
	a.recentCursor = realIdx
}

// applyRecentFilter rebuilds rFiltered from the shared search input and the
// favorites-only filter.  When both become empty the filter is cleared while
// the selected entry keeps its position in the full history.
func (a *App) applyRecentFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	a.ensurePlayCountsForQuery(raw)
	a.rQuery = raw
	if !a.recentFilterVisible() && a.rFiltered == nil {
		return
	}
	keepIdx := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		keepIdx = a.rFiltered[a.recentCursor]
	}
	a.rebuildRecentFiltered()
	if !a.recentFilterVisible() {
		if keepIdx >= 0 {
			a.recentCursor = keepIdx
		}
		a.clampRecentCursor()
	}
}

// refreshRecentFilter recomputes the active filter after the history or
// favorites changed.
func (a *App) refreshRecentFilter() {
	a.rebuildRecentFiltered()
}

// toggleRecentFavoritesOnly flips the recent overlay favorites-only filter,
// rebuilds the displayed rows and reports the state in the status bar.
func (a *App) toggleRecentFavoritesOnly() {
	on := !a.rFavoritesOnly
	a.rFavoritesOnly = on
	a.rebuildRecentFiltered()
	a.keepRecentCursorVisible()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clearRecentFilter clears the active recent-overlay filter layer: the search
// query first (keeping favorites-only active), otherwise the favorites-only
// filter.  The cursor returns to the previously selected real history entry.
func (a *App) clearRecentFilter() {
	keepIdx := -1
	if a.rFiltered != nil && a.recentCursor >= 0 && a.recentCursor < len(a.rFiltered) {
		keepIdx = a.rFiltered[a.recentCursor]
	}
	switch {
	case a.rQuery != "":
		a.rQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		if a.rFavoritesOnly {
			a.rFiltered = nil
			a.rebuildRecentFiltered()
			a.recentCursorToReal(keepIdx)
			a.clampRecentCursor()
			return
		}
		a.rFiltered = nil
		if keepIdx >= 0 {
			a.recentCursor = keepIdx
		}
		a.clampRecentCursor()
	case a.rFavoritesOnly:
		a.rFavoritesOnly = false
		a.rFiltered = nil
		if keepIdx >= 0 {
			a.recentCursor = keepIdx
		}
		a.clampRecentCursor()
	}
}

// clampRecentCursor keeps the recent-overlay cursor inside the displayed
// history range (filtered count while a search is active).
func (a *App) clampRecentCursor() {
	n := a.recentViewLen()
	if a.recentCursor >= n {
		a.recentCursor = n - 1
	}
	if a.recentCursor < 0 {
		a.recentCursor = 0
	}
}

// keepRecentCursorVisible scrolls the overlay body so the recent cursor stays
// inside the visible rows.
func (a *App) keepRecentCursorVisible() {
	a.scrollOverlayToCursor(a.recentCursor)
}

// handleRecentKey is the test-facing entry point for the recent overlay.
func (a *App) handleRecentKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayRecent, scopeGlobal}, msg, a.handleRecentAction)
}

// handleRecentAction handles recent-overlay actions.
func (a *App) handleRecentAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionReplayClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearRecentFilter()
		a.keepRecentCursorVisible()
	case actionNavDown:
		if a.recentCursor < a.recentViewLen()-1 {
			a.recentCursor++
			a.keepRecentCursorVisible()
		}
	case actionNavUp:
		if a.recentCursor > 0 {
			a.recentCursor--
			a.keepRecentCursorVisible()
		}
	case actionNavTop:
		a.recentCursor = 0
		a.keepRecentCursorVisible()
	case actionNavBottom:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor = n - 1
			a.keepRecentCursorVisible()
		}
	case actionNavPageDown:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor += a.overlayBodyAvail()
			if a.recentCursor >= n {
				a.recentCursor = n - 1
			}
			a.keepRecentCursorVisible()
		}
	case actionNavPageUp:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor -= a.overlayBodyAvail()
			if a.recentCursor < 0 {
				a.recentCursor = 0
			}
			a.keepRecentCursorVisible()
		}
	case actionReplayExport:
		return a.cmdExportTracks(T("recent_title"), a.recentDisplayedTracks())
	case actionReplaySavePlaylist:
		return a.saveVisiblePlaylist(T("recent_title"), a.recentDisplayedTracks(), "recent_empty")
	case actionReplayCycleWindow:
		a.cycleRecentWindow()
	case actionReplayPlaySel:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		a.closeOverlay()
		return a.cmdPlayTrackByID(t.ID)
	case actionQueueAppend, actionQueueInsert:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		a.enqueueTrackFeedback(t, action == actionQueueInsert)
	case actionAddToPlaylist:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		if a.findTrackByID(t.ID) == nil {
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{t.ID})
	case actionReplayRemove:
		idx := a.recentIndexOf(a.recentCursor)
		if idx < 0 {
			return nil
		}
		t := a.recentTracks[idx]
		entry := undoRecentEntry{track: t}
		if idx < len(a.recentTimes) {
			entry.playedAt = a.recentTimes[idx]
		}
		// Snapshot the entry and the expected post-removal history first.
		expectedTrack := t
		a.recentTracks = append(a.recentTracks[:idx], a.recentTracks[idx+1:]...)
		if idx < len(a.recentTimes) {
			a.recentTimes = append(a.recentTimes[:idx], a.recentTimes[idx+1:]...)
		}
		a.recentSortUndo = nil
		a.undoRecent = &undoRecent{
			kind:      undoRecentRemove,
			entries:   []undoRecentEntry{entry},
			index:     idx,
			title:     expectedTrack.DisplayTitle(),
			expected:  a.recentIDs(),
			cursor:    a.recentCursor,
			expiresAt: time.Now().Add(recentUndoWindow),
		}
		a.recomputeRecentWindow()
		a.clampRecentCursor()
		a.keepRecentCursorVisible()
		a.statusMsg = fmt.Sprintf(T("recent_removed"), t.DisplayTitle())
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdRemovePlayHistory(t.ID)
	case actionReplayClear:
		if len(a.recentTracks) == 0 {
			return nil
		}
		entries := make([]undoRecentEntry, len(a.recentTracks))
		for i := range a.recentTracks {
			entries[i].track = a.recentTracks[i]
			if i < len(a.recentTimes) {
				entries[i].playedAt = a.recentTimes[i]
			}
		}
		cursor := a.recentCursor
		a.recentTracks = nil
		a.recentTimes = nil
		a.recentWindow = nil
		a.rFiltered = nil
		a.rQuery = ""
		a.rFavoritesOnly = false
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.recentCursor = 0
		a.ovlScrollRow = 0
		a.recentSortUndo = nil
		a.undoRecent = &undoRecent{
			kind:      undoRecentClear,
			entries:   entries,
			expected:  nil,
			cursor:    cursor,
			expiresAt: time.Now().Add(recentUndoWindow),
		}
		a.statusMsg = T("history_cleared")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdClearHistory()
	case actionReplayUndo:
		if a.undoRecentSort() {
			return nil
		}
		return a.undoRecentRestore()
	case actionReplaySort:
		a.handleRecentSort()
	case actionReplaySortDesc:
		a.toggleRecentSortDesc()
	case actionFavoritesOnly:
		a.toggleRecentFavoritesOnly()
	case actionJumpPlaying:
		a.jumpRecentToPlaying()
	}
	return nil
}

// jumpRecentToPlaying moves the recent-overlay cursor to the currently
// playing track (through an active filter when present).
func (a *App) jumpRecentToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.recentViewLen(); pos++ {
		idx := a.recentIndexOf(pos)
		if idx >= 0 && idx < len(a.recentTracks) && a.recentTracks[idx].ID == id {
			a.recentCursor = pos
			a.keepRecentCursorVisible()
			return
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// recentCursorTrack returns the history track under the recent-overlay cursor
// when it still exists in the library, or nil.  Used by likeTarget for
// overlay-scoped favorite toggling.
func (a *App) recentCursorTrack() *library.Track {
	idx := a.recentIndexOf(a.recentCursor)
	if idx < 0 {
		return nil
	}
	t := a.recentTracks[idx]
	if a.findTrackByID(t.ID) == nil {
		return nil
	}
	return &t
}

// cmdLoadTrackStats fetches cumulative play statistics for trackID.
func (a *App) cmdLoadTrackStats(trackID string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil || trackID == "" {
			return trackStatsLoadedMsg{trackID: trackID}
		}
		stats, err := a.st.TrackPlayStats(trackID)
		if err != nil {
			return trackStatsLoadedMsg{trackID: trackID}
		}
		history, err := a.st.TrackPlaySummary(trackID, ActiveRecentPlaysLimit())
		if err != nil {
			history = store.PlayHistorySummary{}
		}
		playlists, err := a.st.PlaylistsForTrack(trackID)
		if err != nil {
			playlists = nil
		}
		var resumeMs int64
		if ms, ok, err := a.st.ResumePosition(trackID); err == nil && ok {
			resumeMs = ms
		}
		lyricsOffsetMs := loadLyricsOffset(a.st, trackID).Milliseconds()
		return trackStatsLoadedMsg{trackID: trackID, stats: stats, history: history, playlists: playlists, resumeMs: resumeMs, lyricsOffsetMs: lyricsOffsetMs}
	}
}

// recordPlayCmd returns the command that records a successful play.  It is
// called from Update on playResultMsg; the track is ignored when the store is
// unavailable.
func (a *App) recordPlayCmd(track *library.Track) tea.Cmd {
	if track == nil || track.ID == "" {
		return nil
	}
	return a.cmdRecordPlay(track.ID)
}

// recentPlayedAt returns the stored latest play time for the recent overlay
// entry at index i, or the zero time when unknown.
func recentPlayedAt(a *App, i int) time.Time {
	if i < 0 || i >= len(a.recentTimes) {
		return time.Time{}
	}
	return a.recentTimes[i]
}

// formatRelativePlayedAt renders a lightweight relative timestamp for the
// recently-played list.  A zero time yields "" so callers omit the column.
func formatRelativePlayedAt(at, now time.Time, _ Lang) string {
	if at.IsZero() {
		return ""
	}
	d := now.Sub(at)
	if d < time.Minute {
		return T("relative_just_now")
	}
	if d < time.Hour {
		return fmt.Sprintf(T("relative_minutes_ago"), int(d/time.Minute))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf(T("relative_hours_ago"), int(d/time.Hour))
	}
	if d < 48*time.Hour {
		return T("relative_yesterday")
	}
	if d < 7*24*time.Hour {
		return fmt.Sprintf(T("relative_days_ago"), int(d/(24*time.Hour)))
	}
	return at.Format("2006-01-02")
}
