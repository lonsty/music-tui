package tui

import (
	"encoding/json"
	"time"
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

// persistQueueSkipped writes the current skipped flags to the settings store
// when one is attached, so the skip state survives a restart alongside
// queue_ids.
func (a *App) persistQueueSkipped() {
	if a.st == nil {
		return
	}
	a.saveSetting("queue_skipped", encodeQueueSkipped(a.ids, a.skipped))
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
