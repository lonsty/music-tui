# CLI --exclude-skipped modifier for queue export/save/list

## Why

Queued entries can be flagged skipped (persisted in `queue_skipped`), but the
CLI has no way to export/save/list the queue without those entries — scripts
that mirror the effective play order must post-process `--queue-json` by hand.

## What Changes

- New `--exclude-skipped` modifier flag: with `--export-queue`,
  `--save-queue-playlist`, `--queue-tracks` and `--queue-json`, entries still
  flagged skipped are omitted from the output/saved playlist. Missing
  entries and unskipped rows are unchanged; combining with other modes
  exits with code 2.
- README row, CHANGELOG, spec, tests.
