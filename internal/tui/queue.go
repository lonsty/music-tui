package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// findTrackByID returns a copy of the track with the given ID, or nil.
func (a *App) findTrackByID(id string) *library.Track {
	pos := a.trackPos(id)
	if pos < 0 {
		return nil
	}
	t := a.tracks[pos]
	return &t
}

func (a *App) queueHas(id string) bool {
	for _, qid := range a.ids {
		if qid == id {
			return true
		}
	}
	return false
}

// enqueue inserts id at the front (play next) or back of the queue.
// It returns false when the track is already queued.
func (a *App) enqueue(id string, front bool) bool {
	if a.queueHas(id) {
		return false
	}
	if front {
		// Insert in place: grow by one slot and shift the existing entries
		// right; avoids allocating a fresh []string{id} slice per call.
		a.ids = append(a.ids, "")
		copy(a.ids[1:], a.ids[:len(a.ids)-1])
		a.ids[0] = id
	} else {
		a.ids = append(a.ids, id)
	}
	// Re-queuing a track clears any stale skipped flag for it.
	a.setQueueSkipped(id, false)
	return true
}

// captureQueueUndo snapshots the queue before an undoable mutation.  Callers
// that make several enqueue calls (playlists, groups) take one snapshot before
// the loop and commit it once, so u restores the state before the whole batch.
func (a *App) captureQueueUndo(kind undoQueueKind) *undoQueueClear {
	realCursor := a.queueIndexOf(a.cursor)
	if realCursor < 0 {
		realCursor = 0
	}
	return &undoQueueClear{
		kind:      kind,
		ids:       append([]string(nil), a.ids...),
		skipped:   cloneSkipped(a.skipped),
		cursor:    realCursor,
		expiresAt: time.Now().Add(queueUndoWindow),
	}
}

// commitQueueUndo records the post-mutation queue as the snapshot's expected
// state and installs it as the pending undo.
func (a *App) commitQueueUndo(snap *undoQueueClear) {
	snap.expected = append([]string(nil), a.ids...)
	a.undoClear = snap
	a.persistQueue()
}

// enqueueCursor adds the track under the list cursor to the queue.
func (a *App) enqueueCursor(ctx TrackListContext, front bool) tea.Cmd {
	t := ctx.TrackAt(*ctx.CursorPos)
	if t.ID == "" {
		return nil
	}
	a.enqueueTrackFeedback(t, front)
	return nil
}

// appendVisibleToQueue appends every track currently visible in the shared
// track-list context (search, format preference, drill-down, favorites-only
// filter and sort applied) to the tail of the play queue, in display order.
// It skips IDs already queued and duplicates inside the visible list, records
// a single 5-second undo snapshot for the whole batch and reports the number
// of newly queued tracks; a batch that adds nothing leaves the queue and any
// pending undo snapshot untouched and reports the duplicate notice.
func (a *App) appendVisibleToQueue(ctx TrackListContext) {
	if ctx.Count == nil || ctx.TrackAt == nil {
		return
	}
	n := ctx.Count()
	if n <= 0 {
		return
	}
	ids := make([]string, 0, n)
	for pos := 0; pos < n; pos++ {
		ids = append(ids, ctx.TrackAt(pos).ID)
	}
	a.appendVisibleIDsToQueue(ids)
}

// appendVisibleIDsToQueue appends every ID in ids (in display order) to the
// tail of the play queue, skipping empty IDs, IDs repeated inside ids and
// tracks already queued.  It records one 5-second undo snapshot for the whole
// batch and reports the number of newly queued tracks; a batch that adds
// nothing leaves the queue and any pending undo snapshot untouched and
// reports the duplicate notice.
func (a *App) appendVisibleIDsToQueue(ids []string) {
	if len(ids) == 0 {
		return
	}
	snap := a.captureQueueUndo(undoQueueEnqueueOp)
	seen := make(map[string]struct{}, len(ids))
	added := 0
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if a.enqueue(id, false) {
			added++
		}
	}
	if added == 0 {
		a.statusMsg = T("queue_duplicate")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.commitQueueUndo(snap)
	a.statusMsg = fmt.Sprintf(T("queue_added_many"), added)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// appendVisibleTracksToQueue appends the tracks (in display order) to the
// queue, skipping tracks that no longer exist in the library (snapshots such
// as play history or statistics may reference removed tracks).
func (a *App) appendVisibleTracksToQueue(tracks []library.Track) {
	if len(tracks) == 0 {
		return
	}
	ids := make([]string, 0, len(tracks))
	for i := range tracks {
		id := tracks[i].ID
		if id == "" || a.findTrackByID(id) == nil {
			continue
		}
		ids = append(ids, id)
	}
	a.appendVisibleIDsToQueue(ids)
}

// enqueueTrackFeedback inserts track into the play queue (front for "play
// next", back otherwise) and shows the matching transient status message.
// Shared by track lists and the recently-played overlay so both give the same
// duplicate and success feedback.
func (a *App) enqueueTrackFeedback(t library.Track, front bool) {
	if t.ID == "" {
		return
	}
	snap := a.captureQueueUndo(undoQueueEnqueueOp)
	if !a.enqueue(t.ID, front) {
		a.statusMsg = T("queue_duplicate")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.commitQueueUndo(snap)
	if front {
		a.statusMsg = T("queue_added_next")
	} else {
		a.statusMsg = T("queue_added_back")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// popPlayableQueueID removes and returns the first queued track that still
// exists in the library.  Returns "" when the queue is exhausted.
func (a *App) popPlayableQueueID() string {
	if len(a.ids) > 0 {
		// Consuming a queued track invalidates a pending clear-undo snapshot:
		// restoring the pre-clear queue would resurrect consumed items.
		a.undoClear = nil
	}
	// Drop leading entries whose track no longer exists in the library.
	for len(a.ids) > 0 {
		if a.findTrackByID(a.ids[0]) != nil {
			break
		}
		if a.isQueueSkipped(a.ids[0]) {
			delete(a.skipped, a.ids[0])
		}
		a.ids = a.ids[1:]
	}
	if cap(a.ids) > 64 && cap(a.ids) > 4*len(a.ids) {
		// Drop the oversized backing array so popped IDs are not kept
		// reachable through the original buffer.
		a.ids = append([]string(nil), a.ids...)
	}
	// Consume the first entry not flagged skipped.  Skipped entries stay in
	// the queue (visible in the overlay) but are passed over; when every
	// remaining entry is skipped, fall back to the head so playback never
	// dead-ends.
	idx := -1
	for i, id := range a.ids {
		if a.findTrackByID(id) == nil {
			continue
		}
		if !a.isQueueSkipped(id) {
			idx = i
			break
		}
	}
	if idx < 0 && len(a.ids) > 0 {
		idx = 0
		for i, id := range a.ids {
			if a.findTrackByID(id) != nil {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		a.ids = nil
		a.skipped = nil
		a.persistQueue()
		a.refreshQueueFilter()
		a.clampQueueCursor()
		return ""
	}
	id := a.ids[idx]
	a.ids = append(a.ids[:idx], a.ids[idx+1:]...)
	a.setQueueSkipped(id, false)
	a.pruneSkipped()
	a.persistQueue()
	a.refreshQueueFilter()
	a.clampQueueCursor()
	return id
}

// ── Queue overlay filter ─────────────────────────────────────────────────────

// queueViewLen returns the number of rows shown in the queue overlay
// (filtered count while a filter is active).
func (a *App) queueViewLen() int {
	if a.qFiltered != nil {
		return len(a.qFiltered)
	}
	return len(a.ids)
}

// queueIndexOf maps a displayed row position to the real index in ids.
// Returns -1 when pos is out of range.
func (a *App) queueIndexOf(pos int) int {
	if a.qFiltered != nil {
		if pos < 0 || pos >= len(a.qFiltered) {
			return -1
		}
		return a.qFiltered[pos]
	}
	if pos < 0 || pos >= len(a.ids) {
		return -1
	}
	return pos
}

// queueIDAt returns the track ID at displayed position pos, or "".
func (a *App) queueIDAt(pos int) string {
	idx := a.queueIndexOf(pos)
	if idx < 0 {
		return ""
	}
	return a.ids[idx]
}

// queueCursorTrack returns the queue-overlay cursor entry's track when it
// still exists in the library, or nil.
func (a *App) queueCursorTrack() *library.Track {
	id := a.queueIDAt(a.cursor)
	if id == "" {
		return nil
	}
	return a.findTrackByID(id)
}

// queueFilterVisible reports whether a queue overlay filter is active.
func (a *App) queueFilterVisible() bool {
	return a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly
}

// queueEntryVisibleWithPlan reports whether the queue entry id passes the
// active query and hide-skipped filter.  plan is a pre-compiled query plan
// shared across a whole filter rebuild (nil compiles the active query on
// demand when it is non-empty).
func (a *App) queueEntryVisibleWithPlan(id string, plan *library.TrackMatchPlan) bool {
	if a.qHideSkipped && a.isQueueSkipped(id) {
		return false
	}
	if a.qFavoritesOnly && !a.favoriteID(id) {
		return false
	}
	if a.qQuery != "" {
		if plan == nil {
			plan = compileTrackQuery(a.qQuery)
		}
		pos := a.trackPos(id)
		if pos < 0 || pos >= len(a.tracks) || !a.planMatchesTrack(plan, a.tracks[pos]) {
			return false
		}
	}
	return true
}

// rebuildQueueVisibleFilter recomputes qFiltered from qQuery and
// qHideSkipped, keeping the previously selected entry under the cursor when it
// still passes.  When neither filter is active qFiltered becomes nil.
func (a *App) rebuildQueueVisibleFilter() {
	prevReal := -1
	if a.qFiltered != nil && a.cursor >= 0 && a.cursor < len(a.qFiltered) {
		prevReal = a.qFiltered[a.cursor]
	}
	if a.qQuery == "" && !a.qHideSkipped && !a.qFavoritesOnly {
		a.qFiltered = nil
		if prevReal >= 0 && prevReal < len(a.ids) {
			a.cursor = prevReal
		}
		a.clampQueueCursor()
		return
	}
	var plan *library.TrackMatchPlan
	if a.qQuery != "" {
		plan = compileTrackQuery(a.qQuery)
	}
	idxs := make([]int, 0, len(a.ids))
	for i, id := range a.ids {
		if a.queueEntryVisibleWithPlan(id, plan) {
			idxs = append(idxs, i)
		}
	}
	a.qFiltered = idxs
	a.cursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.cursor = i
				break
			}
		}
	}
	a.clampQueueCursor()
}

// setQueueHideSkipped updates the hide-skipped view flag and persists it to
// the queue_hide_skipped setting (written only when the value changes, or when
// persist is forced).
func (a *App) setQueueHideSkipped(on, persist bool) {
	if a.qHideSkipped == on && !persist {
		return
	}
	a.qHideSkipped = on
	if persist && a.st != nil {
		a.saveSetting(store.KeyQueueHideSkipped, sortDescValue(on))
	}
}

// toggleQueueHideSkipped flips the hide-skipped view of the queue overlay.
// Turning it on with no skipped entries leaves the view unchanged and shows a
// notice; otherwise the view is recomputed and the hidden count is reported.
// The choice is persisted so it survives closing the overlay and restarts.
func (a *App) toggleQueueHideSkipped() {
	if !a.qHideSkipped {
		hidden := a.queueSkippedVisibleCount()
		if hidden == 0 {
			a.statusMsg = T("queue_hide_skipped_none")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return
		}
		a.setQueueHideSkipped(true, true)
		a.rebuildQueueVisibleFilter()
		a.ovlScrollRow = 0
		a.keepQueueCursorVisible()
		a.statusMsg = fmt.Sprintf(T("queue_hiding_skipped"), hidden)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.setQueueHideSkipped(false, true)
	a.rebuildQueueVisibleFilter()
	a.ovlScrollRow = 0
	a.keepQueueCursorVisible()
	a.statusMsg = T("queue_showing_skipped")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// setQueueFavoritesOnly updates the queue overlay favorites-only filter and
// persists it to queue_favorites_only (written only when the value changes, or
// when persist is forced).
func (a *App) setQueueFavoritesOnly(on, persist bool) {
	if a.qFavoritesOnly == on && !persist {
		return
	}
	a.qFavoritesOnly = on
	if persist {
		a.saveSetting(store.KeyQueueFavoritesOnly, sortDescValue(on))
	}
}

// toggleQueueFavoritesOnly flips the queue overlay's favorites-only view and
// persists the choice to queue_favorites_only. The filter composes with the
// search query and hide-skipped filters; the cursor stays on the previously
// selected surviving entry when possible.
func (a *App) toggleQueueFavoritesOnly() {
	on := !a.qFavoritesOnly
	a.setQueueFavoritesOnly(on, true)
	a.rebuildQueueVisibleFilter()
	a.ovlScrollRow = 0
	a.keepQueueCursorVisible()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// queueMatches reports whether the queue entry id matches the raw search
// query using the shared library search semantics (field prefixes and the
// default title / artist / album-artist / album match).  Missing tracks never
// match a non-empty query.
func (a *App) queueMatches(id, raw string) bool {
	pos := a.trackPos(id)
	if pos < 0 || pos >= len(a.tracks) {
		return false
	}
	return a.matchTrackQueryInStats(a.tracks[pos], raw)
}

// applyQueueFilter rebuilds qFiltered from the shared search input.  When the
// query becomes empty the filter is cleared while the selected queue entry
// keeps its position in the full queue.
func (a *App) applyQueueFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	a.ensurePlayCountsForQuery(raw)
	if raw == "" && !a.qHideSkipped && !a.qFavoritesOnly {
		if a.qFiltered == nil && a.qQuery == "" {
			return
		}
		keepIdx := -1
		if a.qFiltered != nil && a.cursor >= 0 && a.cursor < len(a.qFiltered) {
			keepIdx = a.qFiltered[a.cursor]
		}
		a.qFiltered = nil
		a.qQuery = ""
		if keepIdx >= 0 {
			a.cursor = keepIdx
		}
		a.clampQueueCursor()
		return
	}
	a.qQuery = raw
	a.rebuildQueueVisibleFilter()
}

// refreshQueueFilter recomputes the active filter after the queue changed.
func (a *App) refreshQueueFilter() {
	if a.qQuery == "" && !a.qHideSkipped && !a.qFavoritesOnly {
		a.clampQueueCursor()
		return
	}
	a.rebuildQueueVisibleFilter()
}

// clearQueueFilter resets the queue overlay filter and the shared input.  The
// cursor returns to the real queue entry that was selected.
func (a *App) clearQueueFilter() {
	keepIdx := -1
	if a.qFiltered != nil && a.cursor >= 0 && a.cursor < len(a.qFiltered) {
		keepIdx = a.qFiltered[a.cursor]
	}
	a.qFiltered = nil
	a.qQuery = ""
	a.setQueueFavoritesOnly(false, true)
	a.setQueueHideSkipped(false, true)
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	if keepIdx >= 0 {
		a.cursor = keepIdx
	}
	a.clampQueueCursor()
}

func (a *App) clampQueueCursor() {
	n := a.queueViewLen()
	if a.cursor >= n {
		a.cursor = n - 1
	}
	if a.cursor < 0 {
		a.cursor = 0
	}
}

// queueSearchScope reports whether the shared search input currently drives
// the queue overlay filter.
func (a *App) queueSearchScope() bool {
	return a.activeOvl == overlayQueueSearch
}

// handleQueueKey is the test-facing entry point for the queue overlay.
func (a *App) handleQueueKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayQueue, scopeGlobal}, msg, a.handleQueueAction)
}

// handleQueueAction handles queue-overlay actions.
func (a *App) handleQueueAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionQueueClose, actionCancel:
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.clearQueueFilter()
		}
		a.closeOverlay()
	case actionClearFilter:
		a.clearQueueFilter()
		a.keepQueueCursorVisible()
	case actionNavDown:
		if a.cursor < a.queueViewLen()-1 {
			a.cursor++
			a.keepQueueCursorVisible()
		}
	case actionNavUp:
		if a.cursor > 0 {
			a.cursor--
			a.keepQueueCursorVisible()
		}
	case actionNavTop:
		a.cursor = 0
		a.keepQueueCursorVisible()
	case actionNavBottom:
		if n := a.queueViewLen(); n > 0 {
			a.cursor = n - 1
			a.keepQueueCursorVisible()
		}
	case actionNavPageDown:
		if n := a.queueViewLen(); n > 0 {
			a.cursor += a.overlayBodyAvail()
			if a.cursor >= n {
				a.cursor = n - 1
			}
			a.keepQueueCursorVisible()
		}
	case actionNavPageUp:
		if n := a.queueViewLen(); n > 0 {
			a.cursor -= a.overlayBodyAvail()
			if a.cursor < 0 {
				a.cursor = 0
			}
			a.keepQueueCursorVisible()
		}
	case actionAddToPlaylist:
		id := a.queueIDAt(a.cursor)
		if id == "" || a.findTrackByID(id) == nil {
			a.statusMsg = T("queue_missing_track")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{id})
	case actionQueueRemove:
		a.clampQueueCursor()
		if idx := a.queueIndexOf(a.cursor); idx >= 0 {
			realCursor := a.queueIndexOf(a.cursor)
			if realCursor < 0 {
				realCursor = 0
			}
			// Record the snapshot with the queue contents right after the
			// removal (expected) so the undo applies only while the queue is
			// still in that state; any later enqueue/move/clear keeps the
			// snapshot but changes the queue, so u reports undo expired.
			snap := &undoQueueClear{
				kind:      undoQueueRemoveOp,
				ids:       append([]string(nil), a.ids...),
				skipped:   cloneSkipped(a.skipped),
				cursor:    realCursor,
				expiresAt: time.Now().Add(queueUndoWindow),
			}
			removedID := a.ids[idx]
			a.ids = append(a.ids[:idx], a.ids[idx+1:]...)
			a.setQueueSkipped(removedID, false)
			a.pruneSkipped()
			a.persistQueue()
			snap.expected = append([]string(nil), a.ids...)
			a.undoClear = snap
			a.refreshQueueFilter()
			a.keepQueueCursorVisible()
		}
	case actionQueueExport:
		// With a filter active only the visible (filtered) entries are
		// exported, in queue order; without a filter this is the full queue.
		tracks := make([]library.Track, 0, a.queueViewLen())
		for pos := 0; pos < a.queueViewLen(); pos++ {
			id := a.queueIDAt(pos)
			if id == "" {
				continue
			}
			t := a.findTrackByID(id)
			if t == nil {
				continue
			}
			tracks = append(tracks, *t)
		}
		return a.cmdExportTracks(T("queue_playlist_default"), tracks)
	case actionQueueSkip, actionQueueUnskip:
		idx := a.queueIndexOf(a.cursor)
		if idx < 0 || a.cursor < 0 || a.cursor >= a.queueViewLen() {
			a.statusMsg = T("queue_skip_none")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		id := a.ids[idx]
		want := action == actionQueueSkip
		if a.isQueueSkipped(id) == want {
			a.statusMsg = T("queue_skip_none")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		a.undoClear = a.queueSkipSnapshot()
		a.setQueueSkipped(id, want)
		a.persistQueue()
		if want {
			a.statusMsg = T("queue_skipped_status")
		} else {
			a.statusMsg = T("queue_unskipped_status")
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	case actionQueuePlaySel:
		return a.playSelectedQueueItem()
	case actionQueuePlayKeep:
		return a.playKeepSelectedQueueItem()
	case actionQueueClearSkipped:
		a.clearQueueSkipped()
	case actionQueueRemoveSkipped:
		a.removeQueueSkipped()
	case actionQueueToggleHideSkipped:
		a.toggleQueueHideSkipped()
	case actionFavoritesOnly:
		a.toggleQueueFavoritesOnly()
	case actionQueueDropPlayed:
		a.dropQueueUpToPlaying()
	case actionQueueMoveDown:
		a.moveQueueCursorUndoable(1)
	case actionQueueMoveUp:
		a.moveQueueCursorUndoable(-1)
	case actionQueueMoveTop:
		a.moveQueueCursorEdge(true)
	case actionQueueMoveBottom:
		a.moveQueueCursorEdge(false)
	case actionQueueShuffle:
		if len(a.ids) <= 1 {
			return nil
		}
		realCursor := a.queueIndexOf(a.cursor)
		if realCursor < 0 {
			realCursor = 0
		}
		snap := &undoQueueClear{
			kind:      undoQueueShuffleOp,
			ids:       append([]string(nil), a.ids...),
			skipped:   cloneSkipped(a.skipped),
			cursor:    realCursor,
			expiresAt: time.Now().Add(queueUndoWindow),
		}
		// Fisher-Yates in place; queueShuffleRand is injectable for tests.
		for i := len(a.ids) - 1; i > 0; i-- {
			j := queueShuffleRand(i + 1)
			a.ids[i], a.ids[j] = a.ids[j], a.ids[i]
		}
		snap.expected = append([]string(nil), a.ids...)
		a.undoClear = snap
		a.persistQueue()
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.qFiltered = nil
			a.qQuery = ""
			a.setQueueFavoritesOnly(false, true)
			a.setQueueHideSkipped(false, true)
			a.searchInput.SetValue("")
			a.searchInput.Blur()
		}
		a.cursor = 0
		a.ovlScrollRow = 0
		a.statusMsg = fmt.Sprintf(T("queue_shuffled"), len(a.ids))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionQueueDedupe:
		if len(a.ids) <= 1 {
			return nil
		}
		seen := make(map[string]struct{}, len(a.ids))
		deduped := make([]string, 0, len(a.ids))
		for _, id := range a.ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			deduped = append(deduped, id)
		}
		removed := len(a.ids) - len(deduped)
		if removed == 0 {
			return nil
		}
		realCursor := a.queueIndexOf(a.cursor)
		if realCursor < 0 {
			realCursor = 0
		}
		snap := &undoQueueClear{
			kind:      undoQueueDedupeOp,
			ids:       append([]string(nil), a.ids...),
			skipped:   cloneSkipped(a.skipped),
			expected:  append([]string(nil), deduped...),
			cursor:    realCursor,
			expiresAt: time.Now().Add(queueUndoWindow),
		}
		a.undoClear = snap
		a.ids = deduped
		a.pruneSkipped()
		a.persistQueue()
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.qFiltered = nil
			a.qQuery = ""
			a.setQueueFavoritesOnly(false, true)
			a.setQueueHideSkipped(false, true)
			a.searchInput.SetValue("")
			a.searchInput.Blur()
		}
		a.cursor = 0
		a.ovlScrollRow = 0
		a.statusMsg = fmt.Sprintf(T("queue_deduped"), removed)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionQueueReverse:
		if len(a.ids) <= 1 {
			return nil
		}
		realCursor := a.queueIndexOf(a.cursor)
		if realCursor < 0 {
			realCursor = 0
		}
		reversed := make([]string, len(a.ids))
		for i, id := range a.ids {
			reversed[len(a.ids)-1-i] = id
		}
		snap := &undoQueueClear{
			kind:      undoQueueReverseOp,
			ids:       append([]string(nil), a.ids...),
			skipped:   cloneSkipped(a.skipped),
			expected:  reversed,
			cursor:    realCursor,
			expiresAt: time.Now().Add(queueUndoWindow),
		}
		a.undoClear = snap
		a.ids = reversed
		// Reversing changes which end is "played first", so stale skip
		// markers no longer describe the intended order; clear them.
		// The undo snapshot above restores the previous markers.
		a.skipped = nil
		a.persistQueue()
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.qFiltered = nil
			a.qQuery = ""
			a.setQueueFavoritesOnly(false, true)
			a.setQueueHideSkipped(false, true)
			a.searchInput.SetValue("")
			a.searchInput.Blur()
		}
		a.cursor = 0
		a.ovlScrollRow = 0
		a.statusMsg = fmt.Sprintf(T("queue_reversed"), len(a.ids))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionQueuePrune:
		if len(a.ids) == 0 {
			return nil
		}
		kept := make([]string, 0, len(a.ids))
		for _, id := range a.ids {
			if pos := a.trackPos(id); pos >= 0 && pos < len(a.tracks) {
				kept = append(kept, id)
			}
		}
		removed := len(a.ids) - len(kept)
		if removed == 0 {
			return nil
		}
		realCursor := a.queueIndexOf(a.cursor)
		if realCursor < 0 {
			realCursor = 0
		}
		snap := &undoQueueClear{
			kind:      undoQueuePruneOp,
			ids:       append([]string(nil), a.ids...),
			skipped:   cloneSkipped(a.skipped),
			expected:  append([]string(nil), kept...),
			cursor:    realCursor,
			expiresAt: time.Now().Add(queueUndoWindow),
		}
		a.undoClear = snap
		a.ids = kept
		a.pruneSkipped()
		a.persistQueue()
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.qFiltered = nil
			a.qQuery = ""
			a.setQueueFavoritesOnly(false, true)
			a.setQueueHideSkipped(false, true)
			a.searchInput.SetValue("")
			a.searchInput.Blur()
		}
		a.cursor = a.queueViewLen() - 1
		if a.cursor < 0 {
			a.cursor = 0
		}
		a.ovlScrollRow = 0
		a.keepQueueCursorVisible()
		a.statusMsg = fmt.Sprintf(T("queue_pruned"), removed)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionQueueMissingLast:
		return a.moveQueueMissingLast()
	case actionQueueClear:
		if len(a.ids) > 0 {
			realCursor := a.queueIndexOf(a.cursor)
			if realCursor < 0 {
				realCursor = 0
			}
			a.undoClear = &undoQueueClear{
				kind:      undoQueueClearOp,
				ids:       append([]string(nil), a.ids...),
				skipped:   cloneSkipped(a.skipped),
				cursor:    realCursor,
				expiresAt: time.Now().Add(queueUndoWindow),
			}
			a.statusMsg = T("queue_cleared")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		a.qFiltered = nil
		a.qQuery = ""
		a.setQueueFavoritesOnly(false, true)
		a.setQueueHideSkipped(false, true)
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.ids = nil
		a.skipped = nil
		a.persistQueue()
		a.cursor = 0
		a.ovlScrollRow = 0
	case actionQueueUndoClear:
		return a.undoQueueClear()
	case actionQueueSort, actionQueueSortDesc:
		if len(a.ids) <= 1 {
			return nil
		}
		realCursor := a.queueIndexOf(a.cursor)
		if realCursor < 0 {
			realCursor = 0
		}
		snap := &undoQueueClear{
			kind:      undoQueueSortOp,
			ids:       append([]string(nil), a.ids...),
			skipped:   cloneSkipped(a.skipped),
			cursor:    realCursor,
			expiresAt: time.Now().Add(queueUndoWindow),
		}
		var next library.SortOrder
		if action == actionQueueSortDesc {
			a.queueSortDesc = !a.queueSortDesc
			next = a.queueSortOrder
		} else {
			next = library.NextSortOrder(a.queueSortOrder)
			a.queueSortOrder = next
			a.queueSortDesc = false
			a.saveSetting(store.KeyQueueSortOrder, library.SortOrderKey(next))
		}
		a.saveSetting(store.KeyQueueSortDesc, sortDescValue(a.queueSortDesc))
		// Sort only the entries that still exist in the library; missing
		// entries keep their original queue positions.
		present := make([]library.Track, 0, len(a.ids))
		slots := make([]int, 0, len(a.ids))
		for i, id := range a.ids {
			pos := a.trackPos(id)
			if pos < 0 || pos >= len(a.tracks) {
				continue
			}
			present = append(present, a.tracks[pos])
			slots = append(slots, i)
		}
		sortTracksByOrder(present, next, a.queueSortDesc, a.playCounts)
		sorted := append([]string(nil), a.ids...)
		for k, slot := range slots {
			sorted[slot] = present[k].ID
		}
		snap.expected = append([]string(nil), sorted...)
		a.ids = sorted
		a.pruneSkipped()
		a.undoClear = snap
		a.persistQueue()
		if a.qQuery != "" || a.qHideSkipped || a.qFavoritesOnly {
			a.qFiltered = nil
			a.qQuery = ""
			a.setQueueFavoritesOnly(false, true)
			a.setQueueHideSkipped(false, true)
			a.searchInput.SetValue("")
			a.searchInput.Blur()
		}
		a.cursor = 0
		a.ovlScrollRow = 0
		if action == actionQueueSortDesc {
			if a.queueSortDesc {
				a.statusMsg = T("sort_desc_on")
			} else {
				a.statusMsg = T("sort_desc_off")
			}
		} else {
			a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(next))
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		if a.needsPlayCountsFor(next) && action == actionQueueSort {
			return a.cmdLoadPlayCounts()
		}
	case actionJumpPlaying:
		a.jumpQueueToPlaying()
	case actionQueueSavePlaylist:
		if a.queueViewLen() == 0 {
			a.statusMsg = T("queue_empty")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		return a.cmdSaveQueuePlaylist()
	}
	return nil
}

// queueSavedMsg reports the result of saving the queue as a playlist.
type queueSavedMsg struct {
	name  string
	count int
	err   error
}

// cmdSaveQueuePlaylist saves the queue as a new playlist named with the
// localised default queue name: the full queue in order, or only the visible
// (filtered) entries in display order while a queue-overlay filter is active.
func (a *App) cmdSaveQueuePlaylist() tea.Cmd {
	n := a.queueViewLen()
	ids := make([]string, 0, n)
	for pos := 0; pos < n; pos++ {
		if id := a.queueIDAt(pos); id != "" {
			ids = append(ids, id)
		}
	}
	return func() tea.Msg {
		if a.st == nil {
			return queueSavedMsg{err: fmt.Errorf("no store")}
		}
		pl, count, err := a.st.CreatePlaylistFromTrackIDs(T("queue_playlist_default"), ids)
		if err != nil {
			return queueSavedMsg{err: err}
		}
		return queueSavedMsg{name: pl.Name, count: count}
	}
}

// cmdSaveTracksPlaylist saves tracks in display order as a new playlist named
// defaultName (with a numeric suffix on collision).  Tracks with an empty ID
// or no longer in the library are skipped and duplicates removed by the
// store.  It reuses queueSavedMsg so the status feedback matches the queue
// overlay save.
func (a *App) cmdSaveTracksPlaylist(defaultName string, tracks []library.Track) tea.Cmd {
	ids := make([]string, 0, len(tracks))
	for i := range tracks {
		if tracks[i].ID != "" {
			ids = append(ids, tracks[i].ID)
		}
	}
	return a.cmdSavePlaylistFromIDs(defaultName, ids)
}

// cmdSavePlaylistFromIDs is the shared command creator behind the queue
// overlay save and the other overlay save actions.
func (a *App) cmdSavePlaylistFromIDs(name string, ids []string) tea.Cmd {
	return func() tea.Msg {
		if a.st == nil {
			return queueSavedMsg{err: fmt.Errorf("no store")}
		}
		pl, count, err := a.st.CreatePlaylistFromTrackIDs(name, ids)
		if err != nil {
			return queueSavedMsg{err: err}
		}
		return queueSavedMsg{name: pl.Name, count: count}
	}
}

// saveVisiblePlaylist saves tracks as a new playlist named defaultName (the
// same title used by the overlay's M3U export).  When no track is visible it
// shows emptyKey's status message and creates nothing.
func (a *App) saveVisiblePlaylist(defaultName string, tracks []library.Track, emptyKey string) tea.Cmd {
	if len(tracks) == 0 {
		a.statusMsg = T(emptyKey)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	return a.cmdSaveTracksPlaylist(defaultName, tracks)
}

// moveQueueMissingLast stably moves every queued entry whose track is not in
// the library to the end of the queue, keeping the relative order of present
// and missing entries.  The move is persisted and undoable via queue.undo_clear
// within the queue undo window; skip flags stay attached to their entries.
func (a *App) moveQueueMissingLast() tea.Cmd {
	if len(a.ids) <= 1 {
		a.statusMsg = T("queue_missing_last_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	present := make([]string, 0, len(a.ids))
	missing := make([]string, 0, len(a.ids))
	for _, id := range a.ids {
		if pos := a.trackPos(id); pos >= 0 && pos < len(a.tracks) {
			present = append(present, id)
		} else {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		a.statusMsg = T("queue_missing_last_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	moved := append(present, missing...)
	if equalQueueIDs(a.ids, moved) {
		a.statusMsg = T("queue_missing_last_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	cursorID := a.queueIDAt(a.cursor)
	snap := a.captureQueueUndo(undoQueueMissingLastOp)
	a.ids = moved
	a.commitQueueUndo(snap)
	a.refreshQueueFilter()
	a.cursor = 0
	if cursorID != "" {
		for row := 0; row < a.queueViewLen(); row++ {
			if a.queueIDAt(row) == cursorID {
				a.cursor = row
				break
			}
		}
	}
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
	a.statusMsg = fmt.Sprintf(T("queue_missing_last_moved"), len(missing))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return nil
}

// removeQueueSkipped removes every queue entry currently flagged skipped and
// clears the skip markers, persisting queue_ids / queue_skipped.  The removal
// is undoable via queue.undo_clear within the queue undo window and keeps the
// cursor on the previously selected entry when it survives.  With no skipped
// entries nothing changes and a localized notice is shown.
func (a *App) removeQueueSkipped() tea.Cmd {
	skippedInQueue := a.queueHiddenCount()
	if skippedInQueue == 0 {
		a.statusMsg = T("queue_remove_skipped_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	cursorID := a.queueIDAt(a.cursor)
	snap := a.captureQueueUndo(undoQueueRemoveSkippedOp)
	kept := make([]string, 0, len(a.ids)-skippedInQueue)
	for _, id := range a.ids {
		if !a.isQueueSkipped(id) {
			kept = append(kept, id)
		}
	}
	a.ids = kept
	a.skipped = nil
	a.commitQueueUndo(snap)
	a.refreshQueueFilter()
	a.cursor = 0
	if cursorID != "" {
		for row := 0; row < a.queueViewLen(); row++ {
			if a.queueIDAt(row) == cursorID {
				a.cursor = row
				break
			}
		}
	}
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
	a.statusMsg = fmt.Sprintf(T("queue_remove_skipped"), skippedInQueue)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return nil
}

// queueUndoWindow is how long a cleared queue can be restored.
const queueUndoWindow = 5 * time.Second

// queueShuffleRand returns a uniformly distributed index in [0, n).  It is a
// variable so tests can substitute a deterministic sequence.
var queueShuffleRand = rand.Intn

// undoQueueClear restores the queue snapshot taken by queue.clear while the
// undo window is open and the queue is still empty.  An expired snapshot, a
// queue that was refilled or an absent snapshot never changes the queue.
func (a *App) undoQueueClear() tea.Cmd {
	u := a.undoClear
	if u == nil {
		a.statusMsg = T("queue_undo_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	expired := time.Now().After(u.expiresAt)
	a.undoClear = nil
	if !expired {
		switch u.kind {
		case undoQueueRemoveOp, undoQueueShuffleOp, undoQueueMoveOp, undoQueueSortOp, undoQueueEnqueueOp, undoQueueDedupeOp, undoQueueReverseOp, undoQueuePruneOp, undoQueueSkipOp, undoQueueDropPlayedOp, undoQueueMissingLastOp, undoQueueRemoveSkippedOp:
			expired = !equalQueueIDs(a.ids, u.expected)
		default:
			expired = len(a.ids) != 0
		}
	}
	if expired {
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.ids = append([]string(nil), u.ids...)
	a.skipped = cloneSkipped(u.skipped)
	a.persistQueue()
	a.refreshQueueFilter()
	// Put the cursor back on the restored entry in the displayed (possibly
	// filtered) list; fall back to clamping when it is hidden by the filter.
	a.cursor = u.cursor
	if a.qFiltered != nil {
		a.cursor = 0
		for i, idx := range a.qFiltered {
			if idx == u.cursor {
				a.cursor = i
				break
			}
		}
	}
	if a.cursor >= a.queueViewLen() {
		a.cursor = a.queueViewLen() - 1
	}
	if a.cursor < 0 {
		a.cursor = 0
	}
	a.ovlScrollRow = 0
	a.keepQueueCursorVisible()
	a.statusMsg = fmt.Sprintf(T("queue_restored"), len(a.ids))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return nil
}

// equalQueueIDs reports whether two queue ID slices are identical in length
// and order (nil and empty are equal).
func equalQueueIDs(a, b []string) bool {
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

// keepQueueCursorVisible scrolls the overlay body so the queue cursor stays
// inside the visible rows.
func (a *App) keepQueueCursorVisible() {
	a.scrollOverlayToCursor(a.cursor)
}

// moveQueueCursor swaps the selected queue entry with its neighbour delta
// positions away and moves the cursor with it.  Boundary moves are no-ops.
// moveQueueCursorUndoable moves the selected queue entry by delta and records
// a 5-second undo snapshot when the queue order actually changed.  An
// out-of-bounds move leaves the queue untouched and keeps any earlier
// snapshot.
func (a *App) moveQueueCursorUndoable(delta int) {
	cur := a.queueIndexOf(a.cursor)
	if cur < 0 || a.cursor < 0 || a.cursor >= a.queueViewLen() {
		a.moveQueueCursor(delta)
		return
	}
	next := cur + delta
	if next < 0 || next >= len(a.ids) {
		a.moveQueueCursor(delta)
		return
	}
	snap := &undoQueueClear{
		kind:      undoQueueMoveOp,
		ids:       append([]string(nil), a.ids...),
		skipped:   cloneSkipped(a.skipped),
		cursor:    cur,
		expiresAt: time.Now().Add(queueUndoWindow),
	}
	a.moveQueueCursor(delta)
	snap.expected = append([]string(nil), a.ids...)
	a.undoClear = snap
}

// moveQueueCursorEdge moves the selected queue entry to the first (top) or
// last slot, following it with the cursor and recording the same 5-second
// undo snapshot as moveQueueCursorUndoable.  Moving an entry already at the
// target edge is a no-op and keeps any earlier snapshot.
func (a *App) moveQueueCursorEdge(top bool) {
	cur := a.queueIndexOf(a.cursor)
	if cur < 0 || a.cursor < 0 || a.cursor >= a.queueViewLen() {
		return
	}
	target := 0
	if !top {
		target = len(a.ids) - 1
	}
	if cur == target || target < 0 {
		return
	}
	snap := &undoQueueClear{
		kind:      undoQueueMoveOp,
		ids:       append([]string(nil), a.ids...),
		skipped:   cloneSkipped(a.skipped),
		cursor:    cur,
		expiresAt: time.Now().Add(queueUndoWindow),
	}
	movedID := a.ids[cur]
	rest := make([]string, 0, len(a.ids)-1)
	rest = append(rest, a.ids[:cur]...)
	rest = append(rest, a.ids[cur+1:]...)
	next := make([]string, 0, len(a.ids))
	next = append(next, rest[:target]...)
	next = append(next, movedID)
	next = append(next, rest[target:]...)
	a.ids = next
	a.persistQueue()
	a.refreshQueueFilter()
	a.cursor = 0
	for i := 0; i < a.queueViewLen(); i++ {
		if a.queueIDAt(i) == movedID {
			a.cursor = i
			break
		}
	}
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
	snap.expected = append([]string(nil), a.ids...)
	a.undoClear = snap
}

func (a *App) moveQueueCursor(delta int) {
	cur := a.queueIndexOf(a.cursor)
	if cur < 0 {
		return
	}
	next := cur + delta
	if next < 0 || next >= len(a.ids) {
		return
	}
	movedID := a.ids[cur]
	a.ids[cur], a.ids[next] = a.ids[next], a.ids[cur]
	a.persistQueue()
	a.refreshQueueFilter()
	// Follow the moved entry in the (possibly filtered) displayed list.
	a.cursor = 0
	for i := 0; i < a.queueViewLen(); i++ {
		if a.queueIDAt(i) == movedID {
			a.cursor = i
			break
		}
	}
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
}

// playSelectedQueueItem plays the queue entry under the cursor, removing it
// and every entry before it from the queue (the played track is consumed,
// matching normal queue advance).  A missing track leaves the queue untouched.
func (a *App) playSelectedQueueItem() tea.Cmd {
	idx := a.queueIndexOf(a.cursor)
	if idx < 0 {
		return nil
	}
	id := a.ids[idx]
	t := a.findTrackByID(id)
	if t == nil {
		a.statusMsg = T("queue_missing_track")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.undoClear = nil
	a.ids = a.ids[idx+1:]
	a.pruneSkipped()
	a.persistQueue()
	a.refreshQueueFilter()
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
	a.closeOverlay()
	return a.cmdPlayTrackByID(id)
}

// playKeepSelectedQueueItem plays the queue entry under the cursor and closes
// the overlay without removing any entries from the queue.  A missing track
// leaves the queue untouched and shows the missing-track notice.
func (a *App) playKeepSelectedQueueItem() tea.Cmd {
	idx := a.queueIndexOf(a.cursor)
	if idx < 0 {
		return nil
	}
	id := a.ids[idx]
	if a.findTrackByID(id) == nil {
		a.statusMsg = T("queue_missing_track")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.closeOverlay()
	return a.cmdPlayTrackByID(id)
}

// dropQueueUpToPlaying removes every queue entry from the head through the
// currently playing track inclusive and records an undoable snapshot.  With
// no playing track, or a playing track not in the queue, nothing changes and
// a notice is shown.
func (a *App) dropQueueUpToPlaying() {
	cut := -1
	if a.currentTrack != nil && a.currentTrack.ID != "" {
		for i, id := range a.ids {
			if id == a.currentTrack.ID {
				cut = i
				break
			}
		}
	}
	if cut < 0 {
		a.statusMsg = T("track_not_in_list")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	snap := a.captureQueueUndo(undoQueueDropPlayedOp)
	removed := cut + 1
	a.ids = append([]string(nil), a.ids[cut+1:]...)
	a.pruneSkipped()
	a.commitQueueUndo(snap)
	a.statusMsg = fmt.Sprintf(T("queue_dropped_played"), removed)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	a.refreshQueueFilter()
	a.clampQueueCursor()
	a.keepQueueCursorVisible()
}

// jumpQueueToPlaying moves the queue-overlay cursor to the row of the
// currently playing track (through an active filter when present).  With no
// playing track or a track not in the queue it leaves the cursor alone and
// shows a localized message.
func (a *App) jumpQueueToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.queueViewLen(); pos++ {
		if a.queueIDAt(pos) == id {
			a.cursor = pos
			a.keepQueueCursorVisible()
			return
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}
