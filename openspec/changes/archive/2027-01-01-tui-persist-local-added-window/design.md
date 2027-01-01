# Design

- `store.KeyLocalAddedWindowDays = "local_added_window_days"` sits next to the
  other Local view preference keys. The value is written with
  `windowDaysValue` and parsed with the shared `parseWindowDays` helper added
  for the overlay windows (`state.go`), so only the six presets are accepted.
- `restoredPrefs` gains `addedWindowDays`; `NewApp` seeds
  `LibraryState.addedWindowDays`.
- `cycleAddedWindow` saves the new value after `cycleWindowPreset`.
  `clearAddedWindow` and the two inline Esc-cascade resets (track list
  `clearSearchFilter` and `clearLocalGroupFilters` via `clearAddedWindow`)
  save `0` so the preference does not resurrect a window the user cleared.
- All existing window behaviour (UTC day buckets, zero `AddedAt` excluded,
  groups/drilldowns/search/favorites composition, title chip, bulk actions)
  is unchanged; only persistence differs.
