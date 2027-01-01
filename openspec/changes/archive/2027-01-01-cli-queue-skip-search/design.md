# Design

- `cli_args.go`: `queueSkipPlaylist []string`, `queueSkipSearch []string`
  (`stringListFlag`); validations for non-empty values mirroring
  `--queue-remove-playlist` / `--queue-remove-search`; modeCount entry adds
  `queueSkipPlaylistSet || queueSkipSearchSet` to the existing
  `queueSkipSet || queueUnskipSet` slot; conflict case unchanged (covers all).
- `main.go`: dispatch unchanged condition extended with the two new lists;
  `runQueueSkip(st, cli.queueSkip, cli.queueSkipPlaylist, cli.queueSkipSearch, cli.queueUnskip, ...)`.
- `cli_queue.go`: `runQueueSkip(st, skipPaths, skipPlaylists, skipQueries, unskipPaths, dryRun, stdout, stderr)`:
  resolve playlist names via `lookupPlaylistForCLI` and `GetPlaylistTracks`
  (Favorites supported); resolve queries via `matchLibraryTracks` (shared
  search semantics, library tracks only); map matched track IDs to queued
  IDs; apply skip then unskip; skip count counts newly skipped IDs only.
