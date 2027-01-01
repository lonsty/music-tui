# CLI clear queue skip markers

## Why

The TUI queue overlay can clear all skip markers with `U`, and the CLI can
set/unset individual markers with `--queue-skip` / `--queue-unskip`, but there
is no CLI command to clear every marker at once.  Also, `--clear-queue` empties
`queue_ids` without clearing the persisted `queue_skipped` setting, leaving
stale skip markers behind in the settings table (the TUI clears them when the
queue is emptied).

## What Changes

- New `--clear-queue-skipped` CLI mode (supports `--dry-run`): removes every
  skip marker of the persisted queue, writes `queue_skipped` as empty and
  prints `Cleared N skip markers` (`Would clear N skip markers` on dry-run),
  where N counts markers still referencing queued IDs.  Combines with no other
  mode (exit 2).
- `--clear-queue` also clears `queue_skipped` so no stale markers remain.
- README CLI table row, CHANGELOG bullet, spec delta, tests.
