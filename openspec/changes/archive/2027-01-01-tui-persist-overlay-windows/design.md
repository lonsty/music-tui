# Design

## Settings

- `store.KeyRecentDays = "recent_days"`, `store.KeyTopPlayedDays =
  "top_played_days"`, `store.KeyListeningStatsDays = "listening_stats_days"`.
- Values are decimal day counts matching `windowPresets`: `"0"` (all time,
  the default), `"1"`, `"7"`, `"30"`, `"90"`, `"365"`. Missing, blank,
  non-numeric or unlisted values parse to 0 (all time). A negative value also
  maps to 0.
- Helper `parseWindowDays(raw string) int` and `windowDaysValue(days int)
  string` live next to the other overlay preference helpers in `state.go`.

## Wiring

- `restoredPrefs` gains `recentDays`, `tpDays`, `lsDays`; `NewApp` seeds the
  state groups from them (same pattern as the overlay sorts).
- `cycleRecentWindow`, `cycleTopPlayedWindow`, `cycleListeningStatsWindow`
  save the new value after cycling.
- `closeOverlay` and the overlay `open*` functions keep the current day
  window instead of resetting it; `recentDays`/`tpDays`/`lsDays` persist in
  memory and in settings. Clearing filters/sort snapshots still happens as
  before.
- The Local library recently-added window (`addedWindowDays`) stays
  session-only; only the three history overlays persist.
