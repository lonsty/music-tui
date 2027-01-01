# Persist overlay time-window selections

## Why

The recent (`5`), top-played (`6`) and listening-stats (`8`) overlays let users
cycle a `d` time window (All / 1 / 7 / 30 / 90 / 365 days), and the Local
library lets users cycle a recently-added window (`N`) that is session-only
and resets on close. The three history overlays currently reset `recentDays`,
`tpDays` and `lsDays` to "all time" every time the overlay is closed or
reopened, even though the overlay sort preferences now persist. Users who
track a week or a month of listening have to re-select the window every time.

## What Changes

- Add settings keys `recent_days`, `top_played_days` and `listening_stats_days`
  storing the selected window preset (0 for all time, or one of the
  `windowPresets` values 1/7/30/90/365; invalid values fall back to 0).
- Restore these windows at startup and persist them whenever `d` cycles the
  window; closing or reopening an overlay keeps the last selected window
  instead of resetting to all time.
- Spec delta in `playback-history` (MODIFIED the three time-window
  requirements plus the shared first-day/window requirement), README feature
  rows and key tables, CHANGELOG and tests.
