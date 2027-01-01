# Library stats completion ratio and resume position count

## Why

`--stats` reports track counts, duration and size but not how much of the
library has actually been listened to, and the per-track resume feature has
no summary line in stats or session info.

## What Changes

- `--stats` gains after `Total duration:` a `Completion: <pct>%` line showing
  how much of the library's total duration has been played at least once
  (sum of durations for tracks with `play_count > 0` divided by total
  duration, one decimal, `0.0%` when the library is empty or has zero
  duration), and after `Rating distribution:` a
  `Resume positions: <N>` line counting saved resume rows for tracks still
  in the library.
- `--stats-json` adds `listened_duration_ms`, `completion_percent` (number,
  one decimal) and `resume_positions`.
- `--session` adds `Resume positions: <N>` and `--session-json` adds
  `resume_positions`.
- README CLI rows, cli-launcher spec and tests updated.
