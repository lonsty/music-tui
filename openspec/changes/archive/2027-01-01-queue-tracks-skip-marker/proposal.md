# --queue-tracks marks skipped entries

## Why

`--queue-json` exposes a `skipped` boolean per queued entry, and the TUI
overlay draws a `⊘` marker on skipped rows, but the text `--queue-tracks`
listing shows skipped entries identically to normal ones, so scripts and
humans reading the text listing cannot tell which entries would be bypassed.

## What Changes

- `--queue-tracks` appends a trailing `\t⊘` marker column to rows whose
  queue entry is flagged skipped (via `queue_skipped`), leaving non-skipped
  rows unchanged (`artist<TAB>title<TAB>path`), missing entries still
  skipped from the text listing, and the trailing `<N> tracks` line
  unchanged.
- README row, CHANGELOG, spec, tests.
