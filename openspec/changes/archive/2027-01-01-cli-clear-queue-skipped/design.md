# Design

- `cli_args.go`: `clearQueueSkipped bool` field; `fs.Bool("clear-queue-skipped", ...)`; help line after `--clear-queue`; modeCount entry `clearQueueSkippedSet`; conflict switch case; dry-run allow-list adds `!clearQueueSkippedSet`; returned literal `clearQueueSkipped: *clearQueueSkipped`.
- `main.go`: dispatch after `cli.clearQueue` → `runClearQueueSkipped(st, cli.dryRun, os.Stdout, os.Stderr)`.
- `cli_queue.go`: `runClearQueueSkipped(st, dryRun, stdout, stderr) int`: reads `queue_ids` and `queue_skipped`; counts markers whose ID is still in the queue (`countQueuedSkippedMarkers`); dry-run prints `Would clear N skip markers`; otherwise writes `queue_skipped` = "" and prints `Cleared N skip markers`.
- `runClearQueue` additionally clears `queue_skipped` when clearing succeeds.
