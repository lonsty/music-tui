# Design

- keymap: `actionQueueClearSkipped ActionID = "queue.clear_skipped"` key "U",
  scope overlay.queue, groupObject rank 47, labels `hint_queue_clear_skipped`
  / `action_queue_clear_skipped`.
- queue.go `case actionQueueClearSkipped: a.clearQueueSkipped()`:
  count = len(a.skipped); if 0 → status `queue_clear_skipped_none`; else
  snapshot := a.queueSkipSnapshot() (expected = ids); a.skipped = nil;
  a.undoClear = snapshot; persist; status `fmt.Sprintf(T("queue_cleared_skipped"), n)`.
