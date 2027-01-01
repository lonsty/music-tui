package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Library sort order ────────────────────────────────────────────────────────

// cycleSortOrder advances the local library sort order, re-sorts the track
// slice, refreshes the filter/group caches and keeps the cursor on the track
// that was selected before the change.  A 2-second status message shows the
// new order's localised name.
func (a *App) cycleSortOrder() tea.Cmd {
	prevID := ""
	if t := a.cursorTrack(); t != nil {
		prevID = t.ID
	}
	next := library.NextSortOrder(a.sortOrder)
	a.sortOrder = next
	if a.st != nil {
		a.saveSetting(store.KeySortOrder, library.SortOrderKey(next))
	}
	a.sortDesc = false
	if a.st != nil {
		a.saveSetting(store.KeySortDesc, store.ValSortDescNo)
	}
	a.sortLocalTracks(a.tracks)
	a.rebuildTrackPos()
	a.groupsDirty = true
	a.applyFilter()
	a.rebuildShuffleIDs()
	if prevID != "" {
		if pos := a.filteredPos(prevID); pos >= 0 {
			a.cursorPos = pos
		}
	}
	if a.cursorPos >= a.filteredLen() {
		a.cursorPos = a.filteredLen() - 1
	}
	if a.cursorPos < 0 {
		a.cursorPos = 0
	}
	a.syncRowMarquee()
	// Group views render from the group caches; clamp the group cursor to the
	// rebuilt list so it never points past the end.
	if a.view != libraryViewTracks {
		a.clampGroupCursor()
	}
	a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(next))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	if a.needsPlayCountsFor(next) {
		return a.cmdLoadPlayCounts()
	}
	return nil
}

// needsPlayCounts reports whether the active local sort order depends on the
// cumulative play statistics map.
func (a *App) needsPlayCounts() bool {
	return a.needsPlayCountsFor(a.sortOrder)
}

// needsPlayCountsFor reports whether order depends on play statistics.
func (a *App) needsPlayCountsFor(order library.SortOrder) bool {
	return order == library.SortPlayCount || order == library.SortLastPlayed
}

// resyncPlayCountsOrder re-sorts the local library after play counts have
// been loaded while SortPlayCount is active, keeping the cursor on the
// previously selected track.
func (a *App) resyncPlayCountsOrder() {
	if len(a.tracks) == 0 {
		return
	}
	prevID := ""
	if t := a.cursorTrack(); t != nil {
		prevID = t.ID
	}
	a.sortLocalTracks(a.tracks)
	a.rebuildTrackPos()
	a.groupsDirty = true
	a.applyFilter()
	a.rebuildShuffleIDs()
	if prevID != "" {
		if pos := a.filteredPos(prevID); pos >= 0 {
			a.cursorPos = pos
		}
	}
	if a.cursorPos >= a.filteredLen() {
		a.cursorPos = a.filteredLen() - 1
	}
	if a.cursorPos < 0 {
		a.cursorPos = 0
	}
	a.syncRowMarquee()
	if a.view != libraryViewTracks {
		a.clampGroupCursor()
	}
}

// sortTracksByOrder orders tracks in place by a shared library sort order
// and direction, injecting cumulative play statistics for
// library.SortPlayCount and library.SortLastPlayed.  A nil stats map treats
// every track as unplayed.  Local library, queue overlay and playlist
// track-level sorts all go through this helper so the three surfaces share
// identical semantics for every field.
func sortTracksByOrder(tracks []library.Track, order library.SortOrder, desc bool, stats map[string]library.PlaySortStats) {
	if order == library.SortPlayCount || order == library.SortLastPlayed {
		library.SortTracksWithStats(tracks, order, stats, desc)
		return
	}
	if desc {
		library.SortTracksDesc(tracks, order)
		return
	}
	library.SortTracks(tracks, order)
}

// sortLocalTracks orders tracks by the active library sort order and
// direction.
func (a *App) sortLocalTracks(tracks []library.Track) {
	sortTracksByOrder(tracks, a.sortOrder, a.sortDesc, a.playCounts)
}

// toggleSortDesc flips the local library sort direction, persists it and
// re-sorts the library while keeping the cursor on the same track.
func (a *App) toggleSortDesc() {
	prevID := ""
	if t := a.cursorTrack(); t != nil {
		prevID = t.ID
	}
	a.sortDesc = !a.sortDesc
	if a.st != nil {
		v := store.ValSortDescNo
		if a.sortDesc {
			v = store.ValSortDescYes
		}
		a.saveSetting(store.KeySortDesc, v)
	}
	a.sortLocalTracks(a.tracks)
	a.rebuildTrackPos()
	a.groupsDirty = true
	a.applyFilter()
	a.rebuildShuffleIDs()
	if prevID != "" {
		if pos := a.filteredPos(prevID); pos >= 0 {
			a.cursorPos = pos
		}
	}
	if a.cursorPos >= a.filteredLen() {
		a.cursorPos = a.filteredLen() - 1
	}
	if a.cursorPos < 0 {
		a.cursorPos = 0
	}
	a.syncRowMarquee()
	if a.view != libraryViewTracks {
		a.clampGroupCursor()
	}
	if a.sortDesc {
		a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(a.sortOrder)) + " " + T("sort_desc_suffix")
	} else {
		a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(a.sortOrder))
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// toggleSortDescCmd wraps toggleSortDesc and kicks off a play-count load when
// the reversed order is SortPlayCount and no counts are cached yet.
func (a *App) toggleSortDescCmd() tea.Cmd {
	a.toggleSortDesc()
	if a.needsPlayCounts() && a.playCounts == nil {
		return a.cmdLoadPlayCounts()
	}
	return nil
}

// sortDescValue maps a sort direction to its persisted settings value.
func sortDescValue(desc bool) string {
	if desc {
		return store.ValSortDescYes
	}
	return store.ValSortDescNo
}

// clampGroupCursor keeps groupCursor inside the active group list.
func (a *App) clampGroupCursor() {
	n := a.activeGroupCount()
	if a.groupCursor >= n {
		a.groupCursor = n - 1
	}
	if a.groupCursor < 0 {
		a.groupCursor = 0
	}
}
