# Recently-added time window for the Local library

## Why

The local library can be sorted by recently added (`added`), and the recent,
top-played and listening-stats overlays all accept a day-window key (`d`) to
narrow their views to the last 1 / 7 / 30 / 90 / 365 days. The library
itself has no equivalent: there is no quick way to answer "what did I add
this week?" without scanning the full list. Mature players expose a
"recently added" time filter, and the app already carries `AddedAt` on every
track.

## What Changes

- Add a session-only recently-added window to the Local library track list,
  grouped views, drilldowns and the group track view. A new action
  `library.cycle_added_window` bound to `N` (not used in the Local scopes)
  cycles All → 1 day → 7 days → 30 days → 90 days → 365 days → All using the
  same presets as the overlay windows. Tracks with zero `AddedAt` are excluded
  while a window is active.
- The window composes with the search query, format preference and the
  favorites-only filter (existing semantics unchanged); groups and drilldowns
  only contain tracks inside the window; the total-duration label and visible
  tracks (`A` append-visible, `w` export, `S` shuffle-play) follow the window.
- The header shows a window chip while a window is active, the status bar
  reports the window change, and `Esc` (clear-filter cascade) clears the window
  together with the search query and favorites filter.
- The `--query` CLI flag needs nothing new, but grouped/list-help text and
  README key tables document `N`; the keybinding and library-browsing specs
  record the behaviour.
