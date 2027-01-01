# Persist a configurable listening-stats top-list limit

## Why

The listening-statistics overlay (`8`) and `--listening-stats[-json]`/exports
always cap Top tracks, Top artists, Top albums and Top genres at 5 entries.
Users with large libraries want longer rankings, and the TUI already has a
persisted `recent_plays_limit` setting with a preset cycle for the track-info
recent plays. Give the listening-stats rankings the same tunable, persisted
limit instead of a hard-coded 5.

## What Changes

- Add a persisted `listening_stats_top_limit` setting (allowed values
  1..50, default 5), restored at startup; the TUI settings overlay gains a
  `Top list` field cycling the presets 5 / 10 / 20 / 50 and saving the key.
- The TUI listening-stats overlay, its on-screen sections, cursor/navigation
  range, click hit rows and export/save-playlist actions, plus the CLI text
  and JSON output and the `--listening-stats-export-artists/albums/genres`
  modifiers all use the configured limit (default 5 keeps existing output
  unchanged).
- CLI modifier `--listening-stats-top <N>` (positive integer, clamped to
  1..50) overrides the persisted setting for that invocation and is rejected
  unless `--listening-stats` or `--listening-stats-json` is given.
- Spec deltas in `playback-history` (ADDED 收听统计排行条数设置), `cli-launcher`
  (ADDED 收听排行条数命令行旗标), `settings-session` (ADDED 设置面板收听排行
  条数字段), README feature row, CHANGELOG and tests.
