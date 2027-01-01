# Design

- `cmd/music-tui/cli_queue.go runQueueTracksList`: load `queue_skipped`
  setting into a map (same as `runQueueJSON`); for each present entry after
  filtering: if skipped write `%s\t%s\t%s\t⊘\n` else existing format.
  Honour limit counting as today.
