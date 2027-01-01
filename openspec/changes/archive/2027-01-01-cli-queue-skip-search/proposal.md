# CLI queue skip by playlist / search

## Why

The CLI can mark individual queued tracks skipped with `--queue-skip <path>`
and clear all markers with `--clear-queue-skipped`, but there is no way to
mark a whole playlist's queued tracks or every queued track matching a search
query as skipped in one command.  The TUI already marks items in bulk from the
queue overlay, and queue removal already offers `--queue-remove-playlist` /
`--queue-remove-search`; skipping should have the same bulk affordances.

## What Changes

- New repeatable flags `--queue-skip-playlist <name>` and
  `--queue-skip-search <query>`, combinable with each other and with
  `--queue-skip` / `--queue-unskip` in one invocation (same pass, union of
  matched queued tracks; unskip wins when a path matches both).  Unknown
  playlist exits 1; empty name/query exits 2; still conflict with other
  modes (exit 2).  Supports `--dry-run` (prints counts without writing).
  Summary lines are printed once per flag present:
  `Skipped N queued tracks` / `Would skip N queued tracks` and
  `Unskipped N queued tracks` / `Would unskip N queued tracks`.
- `--help`, README CLI table, CHANGELOG, `cli-launcher` spec delta, tests.
