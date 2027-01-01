# Move missing queue entries to the end from the queue overlay

## Why

The CLI already exposes `--queue-missing-last` to push queued entries whose
tracks have left the library to the end of the saved queue. The TUI queue
overlay shows missing entries as `Missing track` and prunes them with `X`
(`queue.prune`), but there is no in-app way to merely reorder them to the
end (keeping them recoverable, e.g. for a temporarily unmounted drive). Add
the same operation to the queue overlay, undoable like the other queue
mutations.

## What Changes

- Bind `queue.missing_last` to `m` in the `queue` overlay scope: stably moves
  every queued entry whose track is not in the library to the end of the
  queue (keeping relative order of present and missing entries), persists
  `queue_ids`, keeps the cursor on the same entry when still visible and
  records a 5-second `queue.undo_clear` undo snapshot that restores the
  previous order.
- When no missing entries exist or the queue is already ordered with missing
  entries last, show a localized no-op status message and change nothing.
- With a search filter or hide-skipped view active, the filtered view is
  recomputed and the cursor stays on the previously selected entry when
  possible.
- Spec deltas in `playback-queue` (ADDED 队列缺失条目移至末尾) and
  `keybinding-system` (ADDED 队列缺失条目移至末尾键位), README feature and
  key table (regenerated), CHANGELOG and tests.
