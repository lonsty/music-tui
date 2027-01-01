# Design

- cli_args: `searchQueueNext := fs.String("search-queue-next", "", "insert matching tracks at the front of the queue and exit")`; cliArgs `searchQueueNext string`; validation requires non-empty; add to mode count array alongside `searchQueueSet`; conflict message in legacy switch (`--search-queue-next cannot be combined with other modes`); dry-run allow list; help text line in search section; dispatch in main.go next to `searchQueue`.
- cli_queue.go: `runSearchQueueNext(st, query string, dryRun bool, sortBy string, limit int, stdout, stderr)`: matched := matchLibraryTracks; sortTracksByField; applyLimit; ids; fresh, _ := freshQueueIDs(st, ids); dryRun prints `Would queue %d tracks next\n`; else prependQueueIDs and print `Queued %d tracks next\n`.
