# CLI queue skip flags

## Why

The TUI queue overlay supports flagging queued entries as skipped (`h`/`H`,
persisted in `queue_skipped`), and `--queue-json` already exposes `skipped`,
but the CLI has no way to set or clear those flags (e.g. for scripting the
queue before launching the TUI).

## What Changes

- New repeatable `--queue-skip <path>` and `--queue-unskip <path>` flags: mark
  (or clear) queued library tracks as skipped in the persisted `queue_skipped`
  setting, skipping paths that are unknown or not currently queued; prints
  `Skipped N queued tracks` / `Unskipped N queued tracks`; supports
  `--dry-run` (`Would skip ...` / `Would unskip ...`); combinable with each
  other in one invocation (skip applied before unskip? no — each given path in
  parameter order is applied per its own list, skip first then unskip so
  unskip wins for a path listed in both).
- `queue_skipped` is cleaned up whenever queue mutations drop IDs (existing
  behaviour only persists skipped from TUI; CLI queue mutations now also prune
  `queue_skipped` entries whose IDs left the queue, sharing a helper).
- README, CHANGELOG (specs + tests).
