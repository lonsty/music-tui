package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Duplicate report overlay ─────────────────────────────────────────────────

// duplicatesViewLen returns the number of rows shown in the duplicate report
// overlay (filtered count while a filter is active).
func (a *App) duplicatesViewLen() int {
	if a.dupFiltered != nil {
		return len(a.dupFiltered)
	}
	return len(a.dupGroups)
}

// duplicatesDisplayOrder returns the group indices in display order: the
// sorted order when dupOrder is set, otherwise identity.
func (a *App) duplicatesDisplayOrder() []int {
	if a.dupOrder != nil {
		return a.dupOrder
	}
	out := make([]int, len(a.dupGroups))
	for i := range out {
		out[i] = i
	}
	return out
}

// duplicatesIndexOf maps a displayed row position to the real index in
// dupGroups.  Returns -1 when pos is out of range.
func (a *App) duplicatesIndexOf(pos int) int {
	if a.dupFiltered != nil {
		if pos < 0 || pos >= len(a.dupFiltered) {
			return -1
		}
		return a.dupFiltered[pos]
	}
	order := a.duplicatesDisplayOrder()
	if pos < 0 || pos >= len(order) {
		return -1
	}
	return order[pos]
}

// rebuildDuplicatesDisplay recomputes dupOrder (when sorted) and dupFiltered
// (when a query is active) from dupGroups, keeping the filter applied to the
// sorted order.
func (a *App) rebuildDuplicatesDisplay() {
	order := make([]int, len(a.dupGroups))
	for i := range order {
		order[i] = i
	}
	switch a.dupSort {
	case duplicatesSortCount:
		sort.SliceStable(order, func(i, j int) bool {
			li, lj := len(a.dupGroups[order[i]].Tracks), len(a.dupGroups[order[j]].Tracks)
			if li != lj {
				return li > lj
			}
			return order[i] < order[j]
		})
	case duplicatesSortQuality:
		sort.SliceStable(order, func(i, j int) bool {
			qi, qj := a.duplicatesBestQuality(order[i]), a.duplicatesBestQuality(order[j])
			if qi != qj {
				return qi < qj
			}
			return order[i] < order[j]
		})
	}
	if a.dupSortDesc {
		for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
			order[i], order[j] = order[j], order[i]
		}
	}
	if a.dupSort == duplicatesSortIdentity && !a.dupSortDesc {
		a.dupOrder = nil
	} else {
		a.dupOrder = order
	}
	if !a.duplicatesFilterVisible() {
		a.dupFiltered = nil
		return
	}
	var plan *library.TrackMatchPlan
	if a.dupQuery != "" {
		plan = compileTrackQuery(a.dupQuery)
	}
	idxs := make([]int, 0, len(order))
	for _, gidx := range order {
		if a.duplicatesGroupVisibleWithPlan(gidx, plan) {
			idxs = append(idxs, gidx)
		}
	}
	a.dupFiltered = idxs
}

// duplicatesGroupFavorite reports whether any member of group gidx is in the
// loaded Favorites set.
func (a *App) duplicatesGroupFavorite(gidx int) bool {
	if gidx < 0 || gidx >= len(a.dupGroups) {
		return false
	}
	for i := range a.dupGroups[gidx].Tracks {
		if a.favoriteID(a.dupGroups[gidx].Tracks[i].ID) {
			return true
		}
	}
	return false
}

// duplicatesGroupVisible reports whether group gidx passes the active search
// query and favorites-only filter.
func (a *App) duplicatesGroupVisible(gidx int) bool {
	return a.duplicatesGroupVisibleWithPlan(gidx, nil)
}

// duplicatesGroupVisibleWithPlan is duplicatesGroupVisible with a
// pre-compiled query plan shared across one display rebuild.
func (a *App) duplicatesGroupVisibleWithPlan(gidx int, plan *library.TrackMatchPlan) bool {
	if a.dupFavoritesOnly && !a.duplicatesGroupFavorite(gidx) {
		return false
	}
	if a.dupQuery != "" {
		if plan == nil {
			plan = compileTrackQuery(a.dupQuery)
		}
		if gidx < 0 || gidx >= len(a.dupGroups) {
			return false
		}
		hit := false
		for i := range a.dupGroups[gidx].Tracks {
			if a.planMatchesTrack(plan, a.dupGroups[gidx].Tracks[i]) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// duplicatesRemoveConfirmWindow is how long the first X press arms the
// remove-duplicates confirmation before it expires.
const duplicatesRemoveConfirmWindow = 5 * time.Second

// duplicatesRemoveArmed reports whether the remove-duplicates confirmation is
// still active (a first X was pressed within the confirmation window).
func (a *App) duplicatesRemoveArmed(now time.Time) bool {
	return !a.dupRemoveArmedAt.IsZero() && now.Sub(a.dupRemoveArmedAt) <= duplicatesRemoveConfirmWindow
}

// clearDuplicatesRemoveConfirm cancels any pending remove-duplicates
// confirmation.
func (a *App) clearDuplicatesRemoveConfirm() {
	a.dupRemoveArmedAt = time.Time{}
}

// duplicatesRemovableIDs returns the IDs of the non-best copies of every
// currently displayed duplicate group (honouring search, favorites-only and
// sort order).  Groups are always at least two-member groups; the best member
// (BestIndex) of each is kept.  The result is de-duplicated and preserves
// group and member order.
func (a *App) duplicatesRemovableIDs() []string {
	seen := make(map[string]struct{})
	var ids []string
	for pos := 0; pos < a.duplicatesViewLen(); pos++ {
		gidx := a.duplicatesIndexOf(pos)
		if gidx < 0 || gidx >= len(a.dupGroups) {
			continue
		}
		g := a.dupGroups[gidx]
		if len(g.Tracks) < 2 {
			continue
		}
		for i := range g.Tracks {
			if i == g.BestIndex {
				continue
			}
			id := g.Tracks[i].ID
			if id == "" {
				continue
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

// handleDuplicatesRemoveDuplicates implements the two-step X confirmation:
// the first press arms the confirmation and reports how many copies would be
// removed; a second press within the window removes them.  With nothing to
// remove it shows a localized notice and does not arm.
func (a *App) handleDuplicatesRemoveDuplicates() tea.Cmd {
	now := time.Now()
	ids := a.duplicatesRemovableIDs()
	if len(ids) == 0 {
		a.clearDuplicatesRemoveConfirm()
		a.statusMsg = T("duplicates_remove_none")
		a.statusMsgExpiry = now.Add(statusMsgDuration)
		return nil
	}
	if a.duplicatesRemoveArmed(now) {
		a.clearDuplicatesRemoveConfirm()
		a.statusMsg = fmt.Sprintf(T("duplicates_remove_confirm"), len(ids))
		a.statusMsgExpiry = now.Add(statusMsgDuration)
		return a.cmdRemoveDuplicateTracks(ids)
	}
	a.dupRemoveArmedAt = now
	a.statusMsg = fmt.Sprintf(T("duplicates_remove_confirm"), len(ids))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return nil
}

// duplicatesRemovedMsg reports the outcome of removing duplicate copies.
type duplicatesRemovedMsg struct {
	ids     []string
	removed int
	err     error
}

// cmdRemoveDuplicateTracks deletes the given track IDs from the store along
// with their orphan references and reports the deleted row count back via
// duplicatesRemovedMsg.
func (a *App) cmdRemoveDuplicateTracks(ids []string) tea.Cmd {
	if a.st == nil || len(ids) == 0 {
		return nil
	}
	st := a.st
	cp := append([]string(nil), ids...)
	return func() tea.Msg {
		n, err := st.DeleteTracksByID(cp)
		return duplicatesRemovedMsg{ids: cp, removed: n, err: err}
	}
}

// applyDuplicatesRemoved reconciles in-memory state after duplicate copies
// were deleted from the store: the library slice, tracking indexes, current
// track (stopping playback when the playing track was removed), queue and
// skip markers, and the duplicate report itself.
func (a *App) applyDuplicatesRemoved(msg duplicatesRemovedMsg) tea.Cmd {
	if msg.err != nil {
		a.statusMsg = fmt.Sprintf(T("duplicates_remove_error"), msg.err.Error())
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	gone := make(map[string]struct{}, len(msg.ids))
	for _, id := range msg.ids {
		gone[id] = struct{}{}
	}
	kept := a.tracks[:0]
	for i := range a.tracks {
		if _, drop := gone[a.tracks[i].ID]; drop {
			continue
		}
		kept = append(kept, a.tracks[i])
	}
	a.tracks = kept
	a.rebuildTrackPos()
	a.groupsDirty = true
	a.applyFilter()
	a.rebuildShuffleIDs()
	// Queue: drop removed IDs while preserving the order of survivors.
	if len(a.ids) > 0 {
		q := a.ids[:0]
		for _, id := range a.ids {
			if _, drop := gone[id]; drop {
				continue
			}
			q = append(q, id)
		}
		a.ids = q
		a.pruneSkipped()
		a.persistQueue()
		a.refreshQueueFilter()
		a.clampQueueCursor()
	}
	// Playing track: stop when it was one of the removed copies.
	titleChanged := false
	if a.currentTrack != nil {
		if _, drop := gone[a.currentTrack.ID]; drop {
			a.stopPlayer()
			a.currentTrack = nil
			a.isFavorite = false
			a.clearLyricsState()
			a.resetChipState()
			a.syncMarquees()
			titleChanged = true
		}
	}
	// Duplicate report: recompute groups and display layer, clamp cursor.
	a.dupGroups = library.DuplicateGroups(a.tracks)
	a.rebuildDuplicatesDisplay()
	a.clampDuplicatesCursor()
	a.keepDuplicatesCursorVisible()
	a.statusMsg = fmt.Sprintf(T("duplicates_removed"), msg.removed)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	var cmds []tea.Cmd
	if a.st != nil {
		cmds = append(cmds, a.cmdLoadFavoritesSet())
		if a.needsPlayCounts() {
			cmds = append(cmds, a.cmdLoadPlayCounts())
		}
	}
	if titleChanged {
		if wt := a.windowTitleCmd(); wt != nil {
			cmds = append(cmds, wt)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	if len(cmds) == 1 {
		return cmds[0]
	}
	return tea.Batch(cmds...)
}

// duplicatesBestQuality returns the library format-quality rank of the best
// member of group gidx (0 when the group is empty).
func (a *App) duplicatesBestQuality(gidx int) int {
	if gidx < 0 || gidx >= len(a.dupGroups) {
		return 0
	}
	g := a.dupGroups[gidx]
	if g.BestIndex < 0 || g.BestIndex >= len(g.Tracks) {
		return 0
	}
	return library.QualityOf(g.Tracks[g.BestIndex].Format())
}

// duplicatesAt returns the group at displayed position pos.
func (a *App) duplicatesAt(pos int) (library.DuplicateGroup, bool) {
	idx := a.duplicatesIndexOf(pos)
	if idx < 0 {
		return library.DuplicateGroup{}, false
	}
	return a.dupGroups[idx], true
}

// duplicatesFilterVisible reports whether a duplicate-report filter is active.
func (a *App) duplicatesFilterVisible() bool {
	return a.dupQuery != "" || a.dupFavoritesOnly
}

// duplicatesSearchScope reports whether the shared search input currently
// drives the duplicate-report filter.
func (a *App) duplicatesSearchScope() bool {
	return a.activeOvl == overlayDuplicatesSearch
}

// applyDuplicatesFilter rebuilds dupFiltered from the shared search input,
// preserving the active sort order.
func (a *App) applyDuplicatesFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	a.ensurePlayCountsForQuery(raw)
	wasFiltered := a.duplicatesFilterVisible()
	a.dupQuery = raw
	if a.duplicatesFilterVisible() {
		if raw != "" || !wasFiltered {
			a.dupCursor = 0
		}
	}
	a.rebuildDuplicatesDisplay()
	if a.duplicatesFilterVisible() {
		a.clampDuplicatesCursor()
	}
}

// toggleDuplicatesFavoritesOnly flips the duplicate-report favorites-only
// filter, rebuilds the display and reports the state in the status bar.
func (a *App) toggleDuplicatesFavoritesOnly() {
	on := !a.dupFavoritesOnly
	a.dupFavoritesOnly = on
	a.saveSetting(store.KeyDuplicatesFavoritesOnly, sortDescValue(on))
	if on {
		a.dupCursor = 0
	}
	a.rebuildDuplicatesDisplay()
	a.clampDuplicatesCursor()
	a.keepDuplicatesCursorVisible()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clearDuplicatesFilter clears the active duplicate-report filter layer: the
// search query first (keeping favorites-only active), otherwise the
// favorites-only filter.
func (a *App) clearDuplicatesFilter() {
	switch {
	case a.dupQuery != "":
		a.dupQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		a.rebuildDuplicatesDisplay()
		a.clampDuplicatesCursor()
	case a.dupFavoritesOnly:
		a.dupFavoritesOnly = false
		a.saveSetting(store.KeyDuplicatesFavoritesOnly, sortDescValue(false))
		a.rebuildDuplicatesDisplay()
		a.clampDuplicatesCursor()
	}
}

// duplicatesSortLabel returns the localized label for a duplicate sort order.
func duplicatesSortLabel(o duplicatesSortOrder) string {
	switch o {
	case duplicatesSortCount:
		return T("sort_dup_count")
	case duplicatesSortQuality:
		return T("sort_dup_quality")
	default:
		return T("sort_dup_identity")
	}
}

// duplicatesGroupKey returns a stable identity string for group gidx used by
// the sort undo snapshot (group contents do not change while the overlay is
// open).
func (a *App) duplicatesGroupKey(gidx int) string {
	if gidx < 0 || gidx >= len(a.dupGroups) {
		return ""
	}
	g := a.dupGroups[gidx]
	if len(g.Tracks) == 0 {
		return ""
	}
	return library.DuplicateIdentity(g.Tracks[0])
}

// duplicatesDisplayKeys returns the group keys in current display order.
func (a *App) duplicatesDisplayKeys() []string {
	n := a.duplicatesViewLen()
	out := make([]string, 0, n)
	for pos := 0; pos < n; pos++ {
		if idx := a.duplicatesIndexOf(pos); idx >= 0 {
			out = append(out, a.duplicatesGroupKey(idx))
		}
	}
	return out
}

// duplicatesCursorKey returns the key of the group under the overlay cursor.
func (a *App) duplicatesCursorKey() string {
	idx := a.duplicatesIndexOf(a.dupCursor)
	if idx < 0 {
		return ""
	}
	return a.duplicatesGroupKey(idx)
}

// captureDuplicatesSortSnapshot records the display order and cursor before a
// sort or reverse so u can restore them within the undo window.
func (a *App) captureDuplicatesSortSnapshot() (order []string, cursorID string) {
	return a.duplicatesDisplayKeys(), a.duplicatesCursorKey()
}

// finishDuplicatesSortSnapshot arms the 5-second undo snapshot after a sort or
// reverse using the pre-action order and cursor captured by the caller.
func (a *App) finishDuplicatesSortSnapshot(order []string, cursorID string) {
	a.dupSortUndo = &undoOverlaySort{
		order:     order,
		after:     a.duplicatesDisplayKeys(),
		cursorID:  cursorID,
		expiresAt: time.Now().Add(recentUndoWindow),
	}
}

// handleDuplicatesSort advances the duplicate report sort cycle and rebuilds
// the display order. Cursor, filter results and operations follow the new
// display order; the previous order is kept for a 5-second undo.
func (a *App) handleDuplicatesSort() {
	if len(a.dupGroups) == 0 {
		return
	}
	order, cursorID := a.captureDuplicatesSortSnapshot()
	next := a.dupSort + 1
	if next >= duplicatesSortOrderCount {
		next = duplicatesSortIdentity
	}
	a.dupSort = next
	a.dupSortDesc = false
	a.saveSetting(store.KeyDuplicatesSort, duplicatesSortValue(next))
	a.saveSetting(store.KeyDuplicatesSortDesc, sortDescValue(false))
	a.rebuildDuplicatesDisplay()
	a.clampDuplicatesCursor()
	a.finishDuplicatesSortSnapshot(order, cursorID)
	a.statusMsg = fmt.Sprintf(T("sort_status"), duplicatesSortLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// handleDuplicatesSortDesc flips the duplicate report sort direction and
// rebuilds the display order.
func (a *App) handleDuplicatesSortDesc() {
	if len(a.dupGroups) == 0 {
		return
	}
	order, cursorID := a.captureDuplicatesSortSnapshot()
	a.dupSortDesc = !a.dupSortDesc
	a.saveSetting(store.KeyDuplicatesSort, duplicatesSortValue(a.dupSort))
	a.saveSetting(store.KeyDuplicatesSortDesc, sortDescValue(a.dupSortDesc))
	a.rebuildDuplicatesDisplay()
	a.clampDuplicatesCursor()
	a.finishDuplicatesSortSnapshot(order, cursorID)
	if a.dupSortDesc {
		a.statusMsg = T("sort_desc_on")
	} else {
		a.statusMsg = T("sort_desc_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// undoDuplicatesSort restores the visible order and cursor before the last
// duplicates.sort / duplicates.sort_desc, resets the sort to identity
// ascending and persists those defaults.  The snapshot is consumed on every
// call; a missing, expired or superseded snapshot reports undo_expired.
func (a *App) undoDuplicatesSort() {
	snap := a.dupSortUndo
	a.dupSortUndo = nil
	if snap == nil {
		a.reportSortUndoExpired()
		return
	}
	order, cursorKey, ok := a.undoOverlaySortRestore(snap, a.duplicatesDisplayKeys())
	if !ok {
		return
	}
	byKey := make(map[string]int, len(a.dupGroups))
	for i := range a.dupGroups {
		byKey[a.duplicatesGroupKey(i)] = i
	}
	restored := make([]library.DuplicateGroup, 0, len(order))
	for _, k := range order {
		if idx, present := byKey[k]; present {
			restored = append(restored, a.dupGroups[idx])
		}
	}
	// Move the groups themselves into the restored order so the identity
	// ascending sort (and any later filter rebuild) keeps showing it.
	if len(restored) == len(a.dupGroups) {
		a.dupGroups = restored
	}
	a.dupSort = duplicatesSortIdentity
	a.dupSortDesc = false
	a.saveSetting(store.KeyDuplicatesSort, duplicatesSortValue(a.dupSort))
	a.saveSetting(store.KeyDuplicatesSortDesc, sortDescValue(false))
	a.dupOrder = nil
	a.dupFiltered = nil
	if a.duplicatesFilterVisible() {
		idxs := make([]int, 0, len(a.dupGroups))
		for gidx := range a.dupGroups {
			if a.duplicatesGroupVisible(gidx) {
				idxs = append(idxs, gidx)
			}
		}
		a.dupFiltered = idxs
	}
	a.dupCursor = 0
	if cursorKey != "" {
		for pos := 0; pos < a.duplicatesViewLen(); pos++ {
			if idx := a.duplicatesIndexOf(pos); idx >= 0 && a.duplicatesGroupKey(idx) == cursorKey {
				a.dupCursor = pos
				break
			}
		}
	}
	a.clampDuplicatesCursor()
	a.keepDuplicatesCursorVisible()
	a.statusMsg = T("sort_restored")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// reportSortUndoExpired shows the shared undo-expired status.
func (a *App) reportSortUndoExpired() {
	a.statusMsg = T("undo_expired")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clampDuplicatesCursor keeps dupCursor inside the displayed range.
func (a *App) clampDuplicatesCursor() {
	n := a.duplicatesViewLen()
	if a.dupCursor >= n {
		a.dupCursor = n - 1
	}
	if a.dupCursor < 0 {
		a.dupCursor = 0
	}
}

// keepDuplicatesCursorVisible scrolls the overlay body so the cursor stays
// inside the visible rows.
func (a *App) keepDuplicatesCursorVisible() {
	a.scrollOverlayToCursor(a.dupCursor)
}

// openDuplicatesOverlay recomputes the duplicate groups from the current
// library and opens the overlay.
func (a *App) openDuplicatesOverlay() {
	a.dupGroups = library.DuplicateGroups(a.tracks)
	a.dupLoaded = true
	a.dupRemoveArmedAt = time.Time{}
	a.activeOvl = overlayDuplicates
	a.ovlScrollRow = 0
	a.dupCursor = 0
	a.dupOrder = nil
	a.dupFiltered = nil
	a.dupSortUndo = nil
	if a.dupQuery != "" {
		a.searchInput.SetValue(a.dupQuery)
	}
	a.applyDuplicatesFilter()
	// Re-apply the persisted sort (openDuplicatesOverlay keeps dupSort and
	// dupSortDesc restored at startup or set by o/O).
	a.rebuildDuplicatesDisplay()
	a.keepDuplicatesCursorVisible()
}

// handleDuplicatesKey is the test-facing entry point for the overlay.
func (a *App) handleDuplicatesKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeOverlayDuplicates, scopeGlobal}, msg, a.handleDuplicatesAction)
}

// handleDuplicatesAction handles duplicate-report overlay actions.
func (a *App) handleDuplicatesAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	// Any action other than the confirming X cancels a pending remove
	// confirmation (Esc, navigation, sorting, filtering, ...).
	if action != actionDuplicatesRemoveDuplicates && !a.dupRemoveArmedAt.IsZero() {
		a.dupRemoveArmedAt = time.Time{}
	}
	switch action {
	case actionDuplicatesClose, actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearDuplicatesFilter()
		a.keepDuplicatesCursorVisible()
	case actionNavDown:
		if a.dupCursor < a.duplicatesViewLen()-1 {
			a.dupCursor++
			a.keepDuplicatesCursorVisible()
		}
	case actionNavUp:
		if a.dupCursor > 0 {
			a.dupCursor--
			a.keepDuplicatesCursorVisible()
		}
	case actionNavTop:
		a.dupCursor = 0
		a.keepDuplicatesCursorVisible()
	case actionNavBottom:
		if n := a.duplicatesViewLen(); n > 0 {
			a.dupCursor = n - 1
			a.keepDuplicatesCursorVisible()
		}
	case actionNavPageDown:
		if n := a.duplicatesViewLen(); n > 0 {
			a.dupCursor += a.overlayBodyAvail()
			if a.dupCursor >= n {
				a.dupCursor = n - 1
			}
			a.keepDuplicatesCursorVisible()
		}
	case actionNavPageUp:
		if n := a.duplicatesViewLen(); n > 0 {
			a.dupCursor -= a.overlayBodyAvail()
			if a.dupCursor < 0 {
				a.dupCursor = 0
			}
			a.keepDuplicatesCursorVisible()
		}
	case actionDuplicatesPlaySel:
		g, ok := a.duplicatesAt(a.dupCursor)
		if !ok || g.BestIndex < 0 || g.BestIndex >= len(g.Tracks) {
			return nil
		}
		best := g.Tracks[g.BestIndex]
		a.closeOverlay()
		return a.cmdPlayTrackByID(best.ID)
	case actionDuplicatesQueueAppend, actionDuplicatesQueueInsert:
		g, ok := a.duplicatesAt(a.dupCursor)
		if !ok {
			return nil
		}
		front := action == actionDuplicatesQueueInsert
		snap := a.captureQueueUndo(undoQueueEnqueueOp)
		added := 0
		skipped := 0
		for i := range g.Tracks {
			idx := i
			if front {
				// Front inserts each shift earlier, so insert in reverse to
				// keep the group's member order at the head of the queue.
				idx = len(g.Tracks) - 1 - i
			}
			if a.enqueue(g.Tracks[idx].ID, front) {
				added++
			} else {
				skipped++
			}
		}
		if added == 0 {
			a.statusMsg = T("queue_duplicate")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		a.commitQueueUndo(snap)
		if front {
			a.statusMsg = fmt.Sprintf(T("queue_group_added_next"), added)
		} else {
			a.statusMsg = fmt.Sprintf(T("queue_group_added_back"), added)
		}
		_ = skipped
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionAddToPlaylist:
		best, ok := a.duplicatesBestTrack()
		if !ok {
			return nil
		}
		return a.openAddToPlaylistOverlay([]string{best.ID})
	case actionJumpPlaying:
		a.jumpDuplicatesToPlaying()
	case actionQueueAppendVisible:
		a.appendVisibleTracksToQueue(a.duplicatesBestTracks())
	case actionDuplicatesExportM3U:
		return a.cmdExportTracks(T("duplicates_title"), a.duplicatesBestTracks())
	case actionDuplicatesExportAllM3U:
		return a.cmdExportTracks(T("duplicates_all_export_name"), a.duplicatesAllMemberTracks())
	case actionDuplicatesSavePlaylist:
		return a.saveVisiblePlaylist(T("duplicates_title"), a.duplicatesBestTracks(), "duplicates_empty")
	case actionDuplicatesSort:
		a.handleDuplicatesSort()
	case actionDuplicatesSortDesc:
		a.handleDuplicatesSortDesc()
	case actionDuplicatesUndoSort:
		a.undoDuplicatesSort()
	case actionDuplicatesRemoveDuplicates:
		return a.handleDuplicatesRemoveDuplicates()
	case actionFavoritesOnly:
		a.toggleDuplicatesFavoritesOnly()
	}
	return nil
}

// duplicatesBestTracks returns the best member of every displayed duplicate
// group (filtered when a filter is active) in display order.
func (a *App) duplicatesBestTracks() []library.Track {
	out := make([]library.Track, 0, a.duplicatesViewLen())
	for pos := 0; pos < a.duplicatesViewLen(); pos++ {
		g, ok := a.duplicatesAt(pos)
		if !ok || g.BestIndex < 0 || g.BestIndex >= len(g.Tracks) {
			continue
		}
		out = append(out, g.Tracks[g.BestIndex])
	}
	return out
}

// duplicatesAllMemberTracks returns every member of every displayed duplicate
// group (filtered when a filter is active) in display order, keeping each
// group's member order.
func (a *App) duplicatesAllMemberTracks() []library.Track {
	out := make([]library.Track, 0, a.duplicatesViewLen()*2)
	for pos := 0; pos < a.duplicatesViewLen(); pos++ {
		g, ok := a.duplicatesAt(pos)
		if !ok {
			continue
		}
		out = append(out, g.Tracks...)
	}
	return out
}

// duplicatesBestTrack returns the selected group's best member when it still
// exists in the library.
func (a *App) duplicatesBestTrack() (library.Track, bool) {
	g, ok := a.duplicatesAt(a.dupCursor)
	if !ok || g.BestIndex < 0 || g.BestIndex >= len(g.Tracks) {
		return library.Track{}, false
	}
	best := g.Tracks[g.BestIndex]
	if a.findTrackByID(best.ID) == nil {
		return library.Track{}, false
	}
	return best, true
}

// duplicatesGroupLike toggles Favorites for every member of the selected
// duplicate group (any favorited member removes the whole group, otherwise
// all unfavorited members are added).
func (a *App) duplicatesGroupLike() tea.Cmd {
	g, ok := a.duplicatesAt(a.dupCursor)
	if !ok || len(g.Tracks) == 0 {
		return nil
	}
	ids := make([]string, 0, len(g.Tracks))
	for i := range g.Tracks {
		if a.findTrackByID(g.Tracks[i].ID) != nil {
			ids = append(ids, g.Tracks[i].ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	first := g.Tracks[0]
	label := library.SanitizeDisplayText(first.DisplayArtist()) + " · " +
		library.SanitizeDisplayText(first.Album) + " · " + first.DisplayTitle()
	return a.toggleFavoriteGroup(ids, label)
}

// duplicatesCursorTrack returns the selected group's best member when it
// still exists in the library, or nil.  Used by infoTarget.
func (a *App) duplicatesCursorTrack() *library.Track {
	best, ok := a.duplicatesBestTrack()
	if !ok {
		return nil
	}
	return &best
}

// jumpDuplicatesToPlaying moves the duplicate-report cursor to the first
// displayed group that contains the currently playing track.
func (a *App) jumpDuplicatesToPlaying() {
	if a.currentTrack == nil {
		a.statusMsg = T("no_track_selected")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	id := a.currentTrack.ID
	for pos := 0; pos < a.duplicatesViewLen(); pos++ {
		g, ok := a.duplicatesAt(pos)
		if !ok {
			continue
		}
		for i := range g.Tracks {
			if g.Tracks[i].ID == id {
				a.dupCursor = pos
				a.keepDuplicatesCursorVisible()
				return
			}
		}
	}
	a.statusMsg = T("track_not_in_list")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// handleDuplicatesSearchAction routes actions resolved in the overlay's
// search input.
func (a *App) handleDuplicatesSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.handleDuplicatesAction(actionDuplicatesPlaySel, msg)
	case actionSearchCancel:
		a.activeOvl = overlayDuplicates
		a.clearDuplicatesFilter()
		a.keepDuplicatesCursorVisible()
		return nil
	case actionNavDown:
		if a.dupCursor < a.duplicatesViewLen()-1 {
			a.dupCursor++
			a.keepDuplicatesCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.dupCursor > 0 {
			a.dupCursor--
			a.keepDuplicatesCursorVisible()
		}
		return nil
	case actionNavTop:
		a.dupCursor = 0
		a.keepDuplicatesCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.duplicatesViewLen(); n > 0 {
			a.dupCursor = n - 1
			a.keepDuplicatesCursorVisible()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}
