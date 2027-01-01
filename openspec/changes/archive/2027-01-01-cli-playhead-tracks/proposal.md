# CLI batch play-history recording without audio

## Why

The CLI never plays audio (all modes open the DB, act once and exit), but
scripts and headless setups often want to mark tracks as listened/played
without opening the TUI — e.g. after syncing an external player, seeding
statistics, or testing.  Today `play_history`, `track_stats` and `play_log`
can only be updated via `--remove-*` / clear modes or the TUI playback path.

## What Changes

- New CLI mode `--record-play <path>` (repeatable) plus modifiers `--played-at
  <unix seconds>` (default now) and `--dry-run`: for each existing library
  track path, records one play (play_history dedup/trim, track_stats count+1
  and last_played_at, play_log append) using the same store method the TUI
  uses (`RecordPlayAt`), then prints `Recorded N plays`.  Unknown path exits 1
  without writing anything; missing/blank paths exit 2; dry-run prints
  `Would record N plays` without writing; combining with other modes exits 2.
- Also `--record-play-search <query>` (repeatable) to record all matching
  library tracks at once (same shared search semantics), printable summary
  `Recorded N plays for M tracks`.
- README CLI table, CHANGELOG, spec delta, tests.
