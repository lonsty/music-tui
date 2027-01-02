package tui

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// isQueueSkipped reports whether id is flagged skipped in the play queue.
func (a *App) isQueueSkipped(id string) bool {
	return a.skipped != nil && a.skipped[id]
}

// setQueueSkipped flags id skipped or clears the flag.  Removing the last
// flag resets the map to nil so an unskipped queue stays allocation-free.
func (a *App) setQueueSkipped(id string, skipped bool) {
	if id == "" {
		return
	}
	if skipped {
		if a.skipped == nil {
			a.skipped = make(map[string]bool)
		}
		a.skipped[id] = true
		return
	}
	if a.skipped == nil {
		return
	}
	delete(a.skipped, id)
	if len(a.skipped) == 0 {
		a.skipped = nil
	}
}

// cloneSkipped copies a skipped-flag map (nil stays nil).
func cloneSkipped(m map[string]bool) map[string]bool {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]bool, len(m))
	for k, v := range m {
		if v {
			out[k] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// pruneSkipped drops flags for IDs no longer present in the queue.
func (a *App) pruneSkipped() {
	if len(a.skipped) == 0 {
		return
	}
	live := make(map[string]bool, len(a.skipped))
	for _, id := range a.ids {
		if a.skipped[id] {
			live[id] = true
		}
	}
	if len(live) == 0 {
		a.skipped = nil
		return
	}
	a.skipped = live
}

// queueSkippedVisibleCount returns how many of the currently displayed queue
// rows are flagged skipped (visible rows only while a filter is active).
func (a *App) queueSkippedVisibleCount() int {
	n := 0
	for pos := 0; pos < a.queueViewLen(); pos++ {
		if idx := a.queueIndexOf(pos); idx >= 0 && a.isQueueSkipped(a.ids[idx]) {
			n++
		}
	}
	return n
}

// queueHiddenCount returns how many queue entries are currently hidden by the
// hide-skipped view: entries still in the queue and flagged skipped.
func (a *App) queueHiddenCount() int {
	n := 0
	for _, id := range a.ids {
		if a.isQueueSkipped(id) {
			n++
		}
	}
	return n
}

// queueSortChip renders the queue overlay title chip shown while the queue is
// sorted by a non-default field or in descending order: the localized field
// label plus the ↓ suffix for descending, following the duplicate and
// playlist overlays.  Returns "" for the default ascending artist/album order.
func (a *App) queueSortChip() string {
	if a.queueSortOrder == library.SortArtistAlbum && !a.queueSortDesc {
		return ""
	}
	label := sortOrderLabel(a.queueSortOrder)
	if a.queueSortDesc {
		label += " " + T("sort_desc_suffix")
	}
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return "  " + label
	}
	return ansiStyled("  "+label, overlay0, "", false)
}

// queueHideSkippedChip renders the title chip shown while the queue overlay's
// hide-skipped view is active and hides at least one entry: the localized
// hidden count followed by the key chip that turns the view off.  Ascii
// terminals get plain text without SGR sequences.
func (a *App) queueHideSkippedChip() string {
	if !a.qHideSkipped {
		return ""
	}
	n := a.queueHiddenCount()
	if n == 0 {
		return ""
	}
	label := fmt.Sprintf(T("queue_hidden_chip"), n)
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return "  " + label + " " + a.renderChip(actionQueueToggleHideSkipped)
	}
	return ansiStyled("  "+label, yellow, "", true) + " " + a.renderChip(actionQueueToggleHideSkipped)
}

// persistQueue writes the current play queue and its skipped flags to the
// settings store immediately after any queue mutation, so the persisted
// queue_ids / queue_skipped always match the in-memory queue (an empty queue
// clears queue_ids).  When no store is attached it is a no-op.
func (a *App) persistQueue() {
	if a.st == nil {
		return
	}
	a.saveSetting(store.KeyQueueIDs, encodeQueueIDs(a.ids))
	a.saveSetting(store.KeyQueueSkipped, encodeQueueSkipped(a.ids, a.skipped))
}

// encodeQueueSkipped serialises skipped IDs in queue order (stable output for
// session saves and tests).  No skipped entries yields "" which clears the
// stored setting.
func encodeQueueSkipped(ids []string, skipped map[string]bool) string {
	if len(skipped) == 0 || len(ids) == 0 {
		return ""
	}
	out := make([]string, 0, len(skipped))
	for _, id := range ids {
		if skipped[id] {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return ""
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

// queueSkipSnapshot captures the skipped flags and cursor for an undoable
// skip toggle.
func (a *App) queueSkipSnapshot() *undoQueueClear {
	realCursor := a.queueIndexOf(a.cursor)
	if realCursor < 0 {
		realCursor = 0
	}
	return &undoQueueClear{
		kind:      undoQueueSkipOp,
		ids:       append([]string(nil), a.ids...),
		expected:  append([]string(nil), a.ids...),
		skipped:   cloneSkipped(a.skipped),
		cursor:    realCursor,
		expiresAt: time.Now().Add(queueUndoWindow),
	}
}
