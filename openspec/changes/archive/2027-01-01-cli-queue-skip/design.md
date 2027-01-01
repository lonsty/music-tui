# Design

- `cmd/music-tui/cli_args.go`: stringListFlag `queueSkip` (`--queue-skip`),
  `queueUnskip` (`--queue-unskip`); validation non-empty; allow combining
  with each other (`--queue-skip` and `--queue-unskip` are one mode), reject
  combining with other modes in the same switch arm list as `queueRemove`;
  help text; cliArgs fields `queueSkip []string`, `queueUnskip []string`.
- `cmd/music-tui/cli_queue.go`: `runQueueSkip(st, skipPaths, unskipPaths,
  dryRun, stdout, stderr) int`:
  - load tracks to map cleaned path → ID.
  - load `queue_ids` and `queue_skipped` (`parseQueueIDs`).
  - for each skip path: resolve ID; if ID absent from queue → ignore; else add
    to set; count additions that actually changed state.
  - for each unskip path: resolve ID; if present in set → remove, count.
  - persist encoded skipped IDs in queue order (JSON array of queued IDs with
    flag set) back into `store.KeyQueueSkipped` (`"[]"`/empty when none).
  - dry-run prints counts without writing.
  - prints `Skipped N queued tracks` and/or `Unskipped N queued tracks` lines
    (each only when its list is non-empty? print both always? print one line
    each for the lists provided).
- `cmd/music-tui/main.go`: dispatch before other queue modes.
- Helper `encodeQueueSkippedFor(ids []string, set map[string]bool) string`
  shared for persisting.
