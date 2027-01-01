# Design

- `store.KeyListeningStatsTopLimit = "listening_stats_top_limit"`; bounds
  `MinListeningStatsTopLimit = 1`, `MaxListeningStatsTopLimit = 50`, default
  `ListeningStatsTopLimit` (5).  `store.ParseListeningStatsTopLimit(raw
  string) int` mirrors `RecentPlaysLimit` (invalid/missing → 5, out of range
  clamped).
- `AggregateListeningStatsWithPlaysTop(rows, tracks, query, limit, top,
  plays)` contains the body of `AggregateListeningStatsWithPlays`; existing
  `AggregateListeningStats*` delegate with `ListeningStatsTopLimit`.  The
  top-N truncation for all four rankings uses `top` (top <= 0 → default).
  Export helpers (`ListeningStatsTracksWithPlays` etc.) gain top-limit aware
  siblings used by the CLI and overlay when a non-default limit is active.
- TUI: `ListeningStatsState.lsTopLimit int` restored from
  `restoredPrefs.lsTopLimit`; `ActiveListeningStatsTopLimit()` exposes the
  process-global value like `ActiveSpeed` for settings display, `recompute
  ListeningStats` and overlay export calls pass it through.  `cmdLoad
  ListeningStats` stays raw; the recompute uses `a.lsTopLimit`.  Changing
  the setting field while the overlay is closed applies on next open; while
  open it re-aggregates through the same recompute that search/window uses.
- Settings field `settingsFieldLSTopLimit` appended to the UI section
  (i18n `settings_ls_top_limit_label`, label text `Listening top list` /
  `收听排行条数`, value `%d`), preset cycle {5, 10, 20, 50} (max preset
  respects 50).
- CLI: `--listening-stats-top <N>` flag stored in `cliArgs.listeningStatsTop
  int`; validation in `cli_args.go` (positive integer, only with listening
  stats modes, conflict with other modes already handled since it is a
  modifier), applied in `main.go` passing an explicit limit override to
  `runListeningStats`/`runListeningStatsJSON`/exports via `computeListening
  Stats` (0 means use the persisted setting).
