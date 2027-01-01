package tui

import (
	"fmt"
	"time"
)

// clearQueueSkipped clears every skipped flag in the queue, persists the
// empty state and records an undoable snapshot.  With no flags set it leaves
// the queue, the undo snapshot and the persisted setting untouched and shows
// a notice.
func (a *App) clearQueueSkipped() {
	n := len(a.skipped)
	if n == 0 {
		a.statusMsg = T("queue_clear_skipped_none")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.undoClear = a.queueSkipSnapshot()
	a.skipped = nil
	a.persistQueueSkipped()
	a.statusMsg = fmt.Sprintf(T("queue_cleared_skipped"), n)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}
