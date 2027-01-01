# Design

- `actionQueueMissingLast ActionID = "queue.missing_last"` bound to `m` in
  `scopeOverlayQueue`, groupObject, label `hint_queue_missing_last` /
  `action_queue_missing_last`, rank 46 (free on `m` in that scope).
- In `handleQueueAction` case `actionQueueMissingLast` → `a.moveQueueMissingLast()`:
  - if `len(a.ids) <= 1` return nil;
  - partition `a.ids` into present (found via `a.trackPos(id) >= 0`) and
    missing, preserving input order (the same rule as `runQueueMissingLast`);
  - if the concatenation equals `a.ids`, set status `queue_missing_last_none`
    and return;
  - capture the undo snapshot via `a.captureQueueUndo(undoQueueMissingLastOp)`
    (new `undoQueueKind` value handled by the existing restore switch and
    `equalQueueIDs` expected check), replace `a.ids`, persist via the queue
    save path used by reverse/dedupe, refresh the filter
    (`refreshQueueFilter`), keep the cursor entry by ID when possible
    (mapping through `queueIndexOf`), and set status
    `queue_missing_last_moved` with the moved count (template `%d`).
- i18n keys EN/ZH: `action_queue_missing_last`, `hint_queue_missing_last`,
  `queue_missing_last_moved` ("Moved %d missing entries to the end" /
  "已将 %d 个缺失条目移至末尾"), `queue_missing_last_none`
  ("No missing queue entries to move" / "队列中没有可移动的缺失条目").
- Reverse (`V`) clears skip flags as before; the missing-last move keeps skip
  flags attached to their entries (ids unchanged, only order changed).
