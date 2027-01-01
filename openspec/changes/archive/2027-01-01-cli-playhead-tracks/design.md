# Design

- `cli_args.go`: `recordPlay []string` (`stringListFlag` `--record-play`),
  `recordPlaySearch []string` (`stringListFlag` `--record-play-search`),
  `playedAt int64` (`String` flag `--played-at`, parsed int64 seconds, 0 =
  now, negative/blank exits 2).  Validation: modeCount entry
  `(recordPlaySet || recordPlaySearchSet) || playedAtSet`; conflict case
  message `--record-play cannot be combined with other modes`; dry-run
  allow-list entry; non-empty checks.
- `main.go`: dispatch before queue modes:
  `runRecordPlays(st, cli.recordPlay, cli.recordPlaySearch, cli.playedAt, cli.dryRun, os.Stdout, os.Stderr)`.
- `cli_history.go`: `runRecordPlays(st, paths, queries []string, playedAt int64, dryRun bool, stdout, stderr io.Writer) int`:
  resolve paths to library IDs (unknown → error exit 1 without writing);
  resolve queries through `matchLibraryTracks`; dedupe IDs preserving order;
  at time `time.Unix(playedAt, 0)` or `time.Now()`; dry-run prints
  `Would record N plays for M tracks`; otherwise call `st.RecordPlayAt(id, at)`
  per ID and print `Recorded N plays for M tracks`.  When only paths are given
  `M` equals number of unique tracks (N == M); summary always uses the
  `Recorded N plays` prefix followed by ` for M tracks` only when queries are
  present (keep simple: always `Recorded N plays` when no queries, and
  `Recorded N plays for M tracks` with queries? Simpler: single format
  `Recorded N plays for M tracks` always).
