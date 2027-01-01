# Persist the Local library recently-added window

## Why

The Local library's `N` (`library.cycle_added_window`) recently-added time
window (All / 1 / 7 / 30 / 90 / 365 days) was introduced as session-only: it
resets on every launch and is dropped on Esc. After the history overlays'
`d` windows became persistent preferences, the Local library window is the
only window that still forgets its selection. Users who browse "added this
week" want that choice to survive restarts like the sort order and the
favorites-only filter.

## What Changes

- Add the settings key `local_added_window_days` (values 0 / 1 / 7 / 30 / 90 /
  365 matching `windowPresets`; missing or invalid values fall back to 0, all
  time).
- Restore `addedWindowDays` at startup, persist it on every `N` cycle and
  whenever Esc or the filter cascade clears the window (writing `0`), so the
  persisted value always matches the active window.
- Spec delta in `library-browsing` (MODIFIED 本地库最近添加时间窗口 with the
  added persistence scenario), README feature row, CHANGELOG and tests.
