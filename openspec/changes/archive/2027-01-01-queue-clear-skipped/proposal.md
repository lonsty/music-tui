# Clear all skip markers in the queue

## Why

Marking several queue entries skipped (`h`) leaves no one-key way to clear
all flags again (only toggling them one by one). Toggling individual flags
exists (`h`/`H`); mature queue UIs offer "clear all flags".

## What Changes

- New queue-overlay action `queue.clear_skipped` bound to `H` when the
  selected row is skipped? No — H is already unskip. Bind `Shift` variant
  unavailable; use `c`? taken. Use `ctrl+h`? Keep it simple: bind `H` to
  unskip remains; add new action `queue.clear_skipped` on key `alt+h`? Hmm.
  Instead: when the selected row is not skipped and NO row... Let's not
  overload.
  Use key `k`? no.
  Choose: `queue.clear_skipped` bound to `H` would conflict. Pick `alt+h`
  ("alt+h") available? Validate checks duplicate keys. `alt+h` is distinct.
  Simpler and discoverable: bind to `ctrl+h`? terminals send backspace. Use
  `alt+h`? Not discoverable on many terminals. Alternative: `x`? taken.
  Use `U` (uppercase u) in overlay.queue — free (u is undo). Good: `U`
  clears every skip marker, undoable with `u` (undoQueueSkipOp snapshot),
  status `Cleared N skip markers`/no-op notice `queue_clear_skipped_none`,
  clears persisted `queue_skipped`.
- README queue key table, CHANGELOG, spec, tests.
