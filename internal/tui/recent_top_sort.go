package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// Shared field comparators for the recent and top-played overlay sorts.
// Every comparator only compares the selected field; stable sorting keeps
// the pre-sort order (recent-first or play-count order) for equal keys.

func sortTitleCmp(a, b library.Track) int {
	la := strings.ToLower(library.SanitizeDisplayText(a.DisplayTitle()))
	lb := strings.ToLower(library.SanitizeDisplayText(b.DisplayTitle()))
	return strings.Compare(la, lb)
}

func sortArtistCmp(a, b library.Track) int {
	aa := a.Artist
	if aa == "" {
		aa = a.AlbumArtist
	}
	ab := b.Artist
	if ab == "" {
		ab = b.AlbumArtist
	}
	return strings.Compare(strings.ToLower(library.SanitizeDisplayText(aa)), strings.ToLower(library.SanitizeDisplayText(ab)))
}

func sortAlbumCmp(a, b library.Track) int {
	return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.Album)), strings.ToLower(library.SanitizeDisplayText(b.Album)))
}

func sortFormatCmp(a, b library.Track) int {
	return strings.Compare(a.Format(), b.Format())
}

func sortYearCmp(a, b library.Track) int {
	ya, yb := strings.TrimSpace(a.Year), strings.TrimSpace(b.Year)
	if ya == yb {
		return 0
	}
	if ya == "" {
		return 1
	}
	if yb == "" {
		return -1
	}
	return strings.Compare(ya, yb)
}

func sortDurationCmp(a, b library.Track) int {
	switch {
	case a.Duration < b.Duration:
		return -1
	case a.Duration > b.Duration:
		return 1
	}
	return 0
}

func sortGenreCmp(a, b library.Track) int {
	ga := strings.ToLower(library.SanitizeDisplayText(a.Genre))
	gb := strings.ToLower(library.SanitizeDisplayText(b.Genre))
	switch {
	case ga == gb:
		return 0
	case ga == "":
		return 1
	case gb == "":
		return -1
	}
	return strings.Compare(ga, gb)
}

// compareRecentPlayedAt compares two play timestamps for the default
// newest-first recent order: newer first, zero times last, equal returns 0.
func compareRecentPlayedAt(tx, ty time.Time) int {
	switch {
	case tx.IsZero() && ty.IsZero():
		return 0
	case tx.IsZero():
		return 1
	case ty.IsZero():
		return -1
	case tx.After(ty):
		return -1
	case ty.After(tx):
		return 1
	}
	return 0
}

// compareTopPlayedDefault compares two top-played entries for the default
// order: play count descending, then last played descending, equal returns 0.
func compareTopPlayedDefault(ex, ey store.PlayStatEntry) int {
	if ex.PlayCount != ey.PlayCount {
		if ex.PlayCount > ey.PlayCount {
			return -1
		}
		return 1
	}
	switch {
	case ex.LastPlayedAt.After(ey.LastPlayedAt):
		return -1
	case ey.LastPlayedAt.After(ex.LastPlayedAt):
		return 1
	}
	return 0
}

// recentSortLabel returns the localized label for a recent sort order.
func recentSortLabel(o recentSortOrder) string {
	switch o {
	case recentSortTitle:
		return T("sort_title")
	case recentSortArtist:
		return T("sort_artist")
	case recentSortAlbum:
		return T("sort_album")
	case recentSortFormat:
		return T("sort_format")
	case recentSortYear:
		return T("sort_year")
	case recentSortDuration:
		return T("sort_duration")
	case recentSortGenre:
		return T("sort_genre")
	case recentSortRating:
		return T("sort_rating")
	default:
		return T("sort_recent_label")
	}
}

// topPlayedSortLabel returns the localized label for a top-played sort order.
func topPlayedSortLabel(o topPlayedSortOrder) string {
	switch o {
	case topPlayedSortTitle:
		return T("sort_title")
	case topPlayedSortArtist:
		return T("sort_artist")
	case topPlayedSortAlbum:
		return T("sort_album")
	case topPlayedSortFormat:
		return T("sort_format")
	case topPlayedSortYear:
		return T("sort_year")
	case topPlayedSortDuration:
		return T("sort_duration")
	case topPlayedSortGenre:
		return T("sort_genre")
	case topPlayedSortRating:
		return T("sort_rating")
	default:
		return T("sort_play_count")
	}
}

// sortFieldChip renders a list or overlay header sort chip: the localized
// field label plus the ↓ suffix when descending, dimmed like the window chip.
// Ascii terminals get plain text without SGR sequences.  Callers return ""
// for the default ascending order.
func sortFieldChip(label string, desc bool) string {
	if desc {
		label += " " + T("sort_desc_suffix")
	}
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return "  " + label
	}
	return ansiStyled("  "+label, subtext0, "", true)
}

// overlaySortChip renders an overlay title sort chip with the shared style.
func overlaySortChip(label string, desc bool) string {
	return sortFieldChip(label, desc)
}

// recentOverlaySortChip returns the recent-overlay title chip for a
// non-default sort field or descending direction, or "" for the default
// recent-first ascending order.
func (a *App) recentOverlaySortChip() string {
	if a.recentSort == recentSortRecent && !a.recentSortDesc {
		return ""
	}
	return overlaySortChip(recentSortLabel(a.recentSort), a.recentSortDesc)
}

// topPlayedOverlaySortChip returns the top-played overlay title chip for a
// non-default sort field or descending direction, or "" for the default
// play-count ascending order.
func (a *App) topPlayedOverlaySortChip() string {
	if a.tpSort == topPlayedSortCount && !a.tpSortDesc {
		return ""
	}
	return overlaySortChip(topPlayedSortLabel(a.tpSort), a.tpSortDesc)
}

// compareTracksByField returns the comparison for the given shared field
// selector: 0 = title, 1 = artist, 2 = album, 3 = format, 4 = year,
// 5 = duration, 6 = genre, 7 = rating (descending, unrated last).  Negative
// values mean "keep order" (no comparator).
func compareTracksByField(field int, a, b library.Track) int {
	switch field {
	case 0:
		return sortTitleCmp(a, b)
	case 1:
		return sortArtistCmp(a, b)
	case 2:
		return sortAlbumCmp(a, b)
	case 3:
		return sortFormatCmp(a, b)
	case 4:
		return sortYearCmp(a, b)
	case 5:
		return sortDurationCmp(a, b)
	case 6:
		return sortGenreCmp(a, b)
	case 7:
		return sortRatingCmp(a, b)
	}
	return 0
}

// sortRatingCmp orders tracks for the overlay rating sort: rated tracks
// before unrated ones, higher ratings first.  It is never reversed by the
// overlay's sort-desc toggle, which flips only the rated tracks so unrated
// entries stay last.
func sortRatingCmp(a, b library.Track) int {
	ra, rb := library.NormalizeRating(a.Rating), library.NormalizeRating(b.Rating)
	switch {
	case ra == rb:
		return 0
	case ra == 0:
		return 1
	case rb == 0:
		return -1
	case ra > rb:
		return -1
	}
	return 1
}

// applyRecentSort reorders recentTracks/recentTimes according to order while
// keeping the parallel slices aligned.  It preserves the selected track under
// the cursor and refreshes an active filter.
func (a *App) applyRecentSort(order recentSortOrder) {
	if order == recentSortRecent {
		a.restoreRecentDefaultOrder()
		return
	}
	field := recentSortFieldIndex(order)
	if field < 0 {
		return
	}
	n := len(a.recentTracks)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		return compareTracksByField(field, a.recentTracks[x], a.recentTracks[y])
	})
	tracks := make([]library.Track, n)
	times := make([]time.Time, len(a.recentTimes))
	if len(a.recentTimes) == n {
		for i, src := range idx {
			tracks[i] = a.recentTracks[src]
			times[i] = a.recentTimes[src]
		}
	} else {
		for i, src := range idx {
			tracks[i] = a.recentTracks[src]
		}
		times = a.recentTimes
	}
	if a.recentSortDesc {
		if order == recentSortRating {
			// Unrated entries stay last; only the rated block reverses, and
			// the parallel times slice moves with it.
			rated := len(tracks)
			for rated > 0 && library.NormalizeRating(tracks[rated-1].Rating) == 0 {
				rated--
			}
			for i, j := 0, rated-1; i < j; i, j = i+1, j-1 {
				tracks[i], tracks[j] = tracks[j], tracks[i]
				if len(times) == len(tracks) {
					times[i], times[j] = times[j], times[i]
				}
			}
		} else {
			for i, j := 0, len(tracks)-1; i < j; i, j = i+1, j-1 {
				tracks[i], tracks[j] = tracks[j], tracks[i]
				if len(times) == len(tracks) {
					times[i], times[j] = times[j], times[i]
				}
			}
		}
	}
	// Remember the selected track ID and re-locate it after filtering.
	selectedID := ""
	if cur, ok := a.recentTrackAtCursor(); ok {
		selectedID = cur.ID
	}
	a.recentTracks = tracks
	a.recentTimes = times
	a.recomputeRecentWindow()
	a.focusRecentTrackID(selectedID)
}

// restoreRecentDefaultOrder puts recentTracks back into the default
// newest-first order (used when the sort cycle returns to the default step).
// Ties keep their relative order.  When the parallel recentTimes slice is out
// of sync (or all zero) the current order is kept as a safe fallback.
func (a *App) restoreRecentDefaultOrder() {
	n := len(a.recentTracks)
	if n < 2 || len(a.recentTimes) != n {
		return
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		// Compare timestamps directly: the slices may already be in another
		// field's order after cycling through the sort steps.
		return compareRecentPlayedAt(a.recentTimes[x], a.recentTimes[y])
	})
	selectedID := ""
	if cur, ok := a.recentTrackAtCursor(); ok {
		selectedID = cur.ID
	}
	tracks := make([]library.Track, n)
	times := make([]time.Time, n)
	for i, src := range idx {
		tracks[i] = a.recentTracks[src]
		times[i] = a.recentTimes[src]
	}
	if a.recentSortDesc {
		for i, j := 0, len(tracks)-1; i < j; i, j = i+1, j-1 {
			tracks[i], tracks[j] = tracks[j], tracks[i]
			times[i], times[j] = times[j], times[i]
		}
	}
	a.recentTracks = tracks
	a.recentTimes = times
	a.recomputeRecentWindow()
	a.focusRecentTrackID(selectedID)
}

func recentSortFieldIndex(order recentSortOrder) int {
	switch order {
	case recentSortTitle:
		return 0
	case recentSortArtist:
		return 1
	case recentSortAlbum:
		return 2
	case recentSortFormat:
		return 3
	case recentSortYear:
		return 4
	case recentSortDuration:
		return 5
	case recentSortGenre:
		return 6
	case recentSortRating:
		return 7
	}
	return -1
}

func topPlayedSortFieldIndex(order topPlayedSortOrder) int {
	switch order {
	case topPlayedSortTitle:
		return 0
	case topPlayedSortArtist:
		return 1
	case topPlayedSortAlbum:
		return 2
	case topPlayedSortFormat:
		return 3
	case topPlayedSortYear:
		return 4
	case topPlayedSortDuration:
		return 5
	case topPlayedSortGenre:
		return 6
	case topPlayedSortRating:
		return 7
	}
	return -1
}

// recentTrackAtCursor returns the history track under the recent cursor.
func (a *App) recentTrackAtCursor() (library.Track, bool) {
	idx := a.recentIndexOf(a.recentCursor)
	if idx < 0 || idx >= len(a.recentTracks) {
		return library.Track{}, false
	}
	return a.recentTracks[idx], true
}

// focusRecentTrackID moves the recent cursor onto id in the displayed
// (possibly filtered) view, or clamps it when the track is gone.
func (a *App) focusRecentTrackID(id string) {
	if id == "" {
		a.clampRecentCursor()
		return
	}
	if a.rFiltered != nil {
		for pos, real := range a.rFiltered {
			if real >= 0 && real < len(a.recentTracks) && a.recentTracks[real].ID == id {
				a.recentCursor = pos
				return
			}
		}
	} else {
		for i := range a.recentTracks {
			if a.recentTracks[i].ID == id {
				a.recentCursor = i
				return
			}
		}
	}
	a.clampRecentCursor()
}

// applyTopPlayedSort reorders tpEntries according to order while keeping the
// selected track under the cursor and refreshing an active filter.
func (a *App) applyTopPlayedSort(order topPlayedSortOrder) {
	field := topPlayedSortFieldIndex(order)
	if field < 0 && order != topPlayedSortCount {
		return
	}
	selectedID := ""
	if cur, ok := a.topPlayedTrackAtCursor(); ok {
		selectedID = cur.ID
	}
	idx := make([]int, len(a.tpEntries))
	for i := range idx {
		idx[i] = i
	}
	if order == topPlayedSortCount {
		slices.SortStableFunc(idx, func(x, y int) int {
			return compareTopPlayedDefault(a.tpEntries[x], a.tpEntries[y])
		})
	} else {
		slices.SortStableFunc(idx, func(x, y int) int {
			return compareTracksByField(field, a.tpEntries[x].Track, a.tpEntries[y].Track)
		})
	}
	sorted := make([]store.PlayStatEntry, len(a.tpEntries))
	for i, src := range idx {
		sorted[i] = a.tpEntries[src]
	}
	if a.tpSortDesc {
		if order == topPlayedSortRating {
			// Keep unrated entries last while reversing only the rated block.
			end := len(sorted)
			for end > 0 && library.NormalizeRating(sorted[end-1].Track.Rating) == 0 {
				end--
			}
			for i, j := 0, end-1; i < j; i, j = i+1, j-1 {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		} else {
			slices.Reverse(sorted)
		}
	}
	a.tpEntries = sorted
	a.recomputeTopPlayedWindow()
	a.focusTopPlayedTrackID(selectedID)
}

func (a *App) topPlayedTrackAtCursor() (library.Track, bool) {
	idx := a.topPlayedIndexOf(a.tpCursor)
	if idx < 0 || idx >= len(a.tpEntries) {
		return library.Track{}, false
	}
	return a.tpEntries[idx].Track, true
}

func (a *App) focusTopPlayedTrackID(id string) {
	if id == "" {
		a.clampTopPlayedCursor()
		return
	}
	if a.tpFiltered != nil {
		for pos, real := range a.tpFiltered {
			if real >= 0 && real < len(a.tpEntries) && a.tpEntries[real].Track.ID == id {
				a.tpCursor = pos
				return
			}
		}
	} else {
		for i := range a.tpEntries {
			if a.tpEntries[i].Track.ID == id {
				a.tpCursor = i
				return
			}
		}
	}
	a.clampTopPlayedCursor()
}

// handleRecentSort advances the recent overlay sort cycle and re-sorts.  The
// pre-sort order and cursor are captured for the 5-second undo (replay.undo)
// and a pending clear/remove undo snapshot is superseded.
func (a *App) handleRecentSort() {
	if len(a.recentTracks) == 0 {
		return
	}
	order := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		order[i] = a.recentTracks[i].ID
	}
	cursorID := ""
	if cur, ok := a.recentTrackAtCursor(); ok {
		cursorID = cur.ID
	}
	next := a.recentSort + 1
	if next >= recentSortOrderCount {
		next = recentSortRecent
	}
	a.recentSort = next
	a.saveSetting(store.KeyRecentSort, recentSortValue(next))
	a.saveSetting(store.KeyRecentSortDesc, sortDescValue(a.recentSortDesc))
	a.applyRecentSort(next)
	after := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		after[i] = a.recentTracks[i].ID
	}
	a.recentSortUndo = &undoOverlaySort{
		order:     order,
		after:     after,
		cursorID:  cursorID,
		expiresAt: time.Now().Add(recentUndoWindow),
	}
	a.undoRecent = nil
	a.keepRecentCursorVisible()
	a.statusMsg = fmt.Sprintf(T("sort_status"), recentSortLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// handleTopPlayedSort advances the top-played overlay sort cycle and re-sorts.
// The pre-sort order and cursor are captured for the 5-second undo and a
// pending stats-clear undo snapshot is superseded.
func (a *App) handleTopPlayedSort() {
	if len(a.tpEntries) == 0 {
		return
	}
	order := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		order[i] = a.tpEntries[i].Track.ID
	}
	cursorID := ""
	if cur, ok := a.topPlayedTrackAtCursor(); ok {
		cursorID = cur.ID
	}
	next := a.tpSort + 1
	if next >= topPlayedSortOrderCount {
		next = topPlayedSortCount
	}
	a.tpSort = next
	a.saveSetting(store.KeyTopPlayedSort, topPlayedSortValue(next))
	a.saveSetting(store.KeyTopPlayedSortDesc, sortDescValue(a.tpSortDesc))
	a.applyTopPlayedSort(next)
	after := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		after[i] = a.tpEntries[i].Track.ID
	}
	a.tpSortUndo = &undoOverlaySort{
		order:     order,
		after:     after,
		cursorID:  cursorID,
		expiresAt: time.Now().Add(topPlayedUndoWindow),
	}
	a.undoTopPlay = nil
	a.keepTopPlayedCursorVisible()
	a.statusMsg = fmt.Sprintf(T("sort_status"), topPlayedSortLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// toggleRecentSortDesc flips the recent overlay sort direction, records a
// 5-second undo snapshot and reports the direction in the status bar.
func (a *App) toggleRecentSortDesc() {
	if len(a.recentTracks) == 0 {
		return
	}
	order, cursorID := a.recentSortOrderIDs()
	a.recentSortDesc = !a.recentSortDesc
	a.saveSetting(store.KeyRecentSort, recentSortValue(a.recentSort))
	a.saveSetting(store.KeyRecentSortDesc, sortDescValue(a.recentSortDesc))
	a.applyRecentSort(a.recentSort)
	after := a.recentTrackIDSequence()
	a.recentSortUndo = &undoOverlaySort{order: order, after: after, cursorID: cursorID, expiresAt: time.Now().Add(recentUndoWindow)}
	a.undoRecent = nil
	a.keepRecentCursorVisible()
	if a.recentSortDesc {
		a.statusMsg = T("sort_desc_on")
	} else {
		a.statusMsg = T("sort_desc_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// toggleTopPlayedSortDesc flips the top-played overlay sort direction.
func (a *App) toggleTopPlayedSortDesc() {
	if len(a.tpEntries) == 0 {
		return
	}
	order, cursorID := a.topPlayedSortOrderIDs()
	a.tpSortDesc = !a.tpSortDesc
	a.saveSetting(store.KeyTopPlayedSort, topPlayedSortValue(a.tpSort))
	a.saveSetting(store.KeyTopPlayedSortDesc, sortDescValue(a.tpSortDesc))
	a.applyTopPlayedSort(a.tpSort)
	after := a.topPlayedTrackIDSequence()
	a.tpSortUndo = &undoOverlaySort{order: order, after: after, cursorID: cursorID, expiresAt: time.Now().Add(topPlayedUndoWindow)}
	a.undoTopPlay = nil
	a.keepTopPlayedCursorVisible()
	if a.tpSortDesc {
		a.statusMsg = T("sort_desc_on")
	} else {
		a.statusMsg = T("sort_desc_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// recentSortOrderIDs returns the current recent-overlay track ID sequence and
// the cursor track ID.
func (a *App) recentSortOrderIDs() (order []string, cursorID string) {
	order = make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		order[i] = a.recentTracks[i].ID
	}
	if cur, ok := a.recentTrackAtCursor(); ok {
		cursorID = cur.ID
	}
	return order, cursorID
}

// recentTrackIDSequence returns the recent-overlay track ID sequence as-is.
func (a *App) recentTrackIDSequence() []string {
	out := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		out[i] = a.recentTracks[i].ID
	}
	return out
}

// topPlayedSortOrderIDs returns the current top-played entry ID sequence and
// the cursor track ID.
func (a *App) topPlayedSortOrderIDs() (order []string, cursorID string) {
	order = make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		order[i] = a.tpEntries[i].Track.ID
	}
	if cur, ok := a.topPlayedTrackAtCursor(); ok {
		cursorID = cur.ID
	}
	return order, cursorID
}

// topPlayedTrackIDSequence returns the top-played entry ID sequence as-is.
func (a *App) topPlayedTrackIDSequence() []string {
	out := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		out[i] = a.tpEntries[i].Track.ID
	}
	return out
}

// undoOverlaySortRestore applies snap against the current overlay IDs: when
// the snapshot is missing, expired or the list no longer matches the
// post-sort order (another sort, remove or clear happened) the snapshot is
// dropped and undo_expired is reported.  Returns the restored order and
// cursor track ID when valid.
func (a *App) undoOverlaySortRestore(snap *undoOverlaySort, currentIDs []string) (order []string, cursorID string, ok bool) {
	if snap == nil {
		return nil, "", false
	}
	expired := time.Now().After(snap.expiresAt) || !sameStringSequence(currentIDs, snap.after)
	if expired {
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil, "", false
	}
	return snap.order, snap.cursorID, true
}

func sameStringSequence(a, b []string) bool {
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

// undoRecentSort restores the order before the last replay.sort.  Returns
// true when it handled the undo (successfully or as expired).
func (a *App) undoRecentSort() bool {
	if a.recentSortUndo == nil {
		return false
	}
	snap := a.recentSortUndo
	a.recentSortUndo = nil
	current := make([]string, len(a.recentTracks))
	for i := range a.recentTracks {
		current[i] = a.recentTracks[i].ID
	}
	order, cursorID, ok := a.undoOverlaySortRestore(snap, current)
	if !ok {
		return true
	}
	byID := make(map[string]int, len(a.recentTracks))
	for i := range a.recentTracks {
		byID[a.recentTracks[i].ID] = i
	}
	tracks := make([]library.Track, 0, len(order))
	times := make([]time.Time, 0, len(order))
	haveTimes := len(a.recentTimes) == len(a.recentTracks)
	for _, id := range order {
		idx, present := byID[id]
		if !present {
			continue
		}
		tracks = append(tracks, a.recentTracks[idx])
		if haveTimes {
			times = append(times, a.recentTimes[idx])
		}
	}
	a.recentTracks = tracks
	if haveTimes {
		a.recentTimes = times
	}
	a.recentSort = recentSortRecent
	a.recentSortDesc = false
	a.saveSetting(store.KeyRecentSort, recentSortValue(a.recentSort))
	a.saveSetting(store.KeyRecentSortDesc, sortDescValue(a.recentSortDesc))
	a.recomputeRecentWindow()
	a.focusRecentTrackID(cursorID)
	a.keepRecentCursorVisible()
	a.statusMsg = T("sort_restored")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return true
}

// undoTopPlayedSort restores the order before the last top_played.sort.
func (a *App) undoTopPlayedSort() bool {
	if a.tpSortUndo == nil {
		return false
	}
	snap := a.tpSortUndo
	a.tpSortUndo = nil
	current := make([]string, len(a.tpEntries))
	for i := range a.tpEntries {
		current[i] = a.tpEntries[i].Track.ID
	}
	order, cursorID, ok := a.undoOverlaySortRestore(snap, current)
	if !ok {
		return true
	}
	byID := make(map[string]int, len(a.tpEntries))
	for i := range a.tpEntries {
		byID[a.tpEntries[i].Track.ID] = i
	}
	entries := make([]store.PlayStatEntry, 0, len(order))
	for _, id := range order {
		idx, present := byID[id]
		if !present {
			continue
		}
		entries = append(entries, a.tpEntries[idx])
	}
	a.tpEntries = entries
	a.tpSort = topPlayedSortCount
	a.tpSortDesc = false
	a.saveSetting(store.KeyTopPlayedSort, topPlayedSortValue(a.tpSort))
	a.saveSetting(store.KeyTopPlayedSortDesc, sortDescValue(a.tpSortDesc))
	a.recomputeTopPlayedWindow()
	a.focusTopPlayedTrackID(cursorID)
	a.keepTopPlayedCursorVisible()
	a.statusMsg = T("sort_restored")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	return true
}

// applyTopPlayedSortDefault restores the default play-count order.
func (a *App) applyTopPlayedSortDefault() {
	n := len(a.tpEntries)
	if n < 2 {
		return
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(x, y int) int {
		return compareTopPlayedDefault(a.tpEntries[x], a.tpEntries[y])
	})
	sorted := make([]store.PlayStatEntry, n)
	for i, src := range idx {
		sorted[i] = a.tpEntries[src]
	}
	if a.tpSortDesc {
		slices.Reverse(sorted)
	}
	a.tpEntries = sorted
	a.recomputeTopPlayedWindow()
	a.clampTopPlayedCursor()
}
