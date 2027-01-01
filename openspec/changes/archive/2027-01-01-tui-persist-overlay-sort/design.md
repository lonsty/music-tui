# Design

- `internal/store/settings_keys.go`: add
  `KeyRecentSort = "recent_sort"`, `KeyRecentSortDesc = "recent_sort_desc"`,
  `KeyTopPlayedSort = "top_played_sort"`, `KeyTopPlayedSortDesc = "top_played_sort_desc"`,
  `KeyDuplicatesSort = "duplicates_sort"`, `KeyDuplicatesSortDesc = "duplicates_sort_desc"`.
- `internal/tui/state.go`: helpers `parseRecentSort(s)`, `recentSortValue(o)`,
  `parseTopPlayedSort(s)`, `topPlayedSortValue(o)`, `parseDuplicatesSort(s)`,
  `duplicatesSortValue(o)`; `recentSortLabel`/`topPlayedSortLabel` already
  exist and `duplicatesSortLabel` exists.
- `internal/tui/new_app.go`: `restoredPrefs` gains `recentSort`, `recentSortDesc`,
  `tpSort`, `tpSortDesc`, `dupSort`, `dupSortDesc`; `restorePreferences` reads
  all six keys; `NewApp` fills `RecentState`, `TopPlayedState`,
  `DuplicatesState` fields.
- `internal/tui/recent_top_sort.go`: `handleRecentSort`, `toggleRecentSortDesc`,
  `handleTopPlayedSort`, `toggleTopPlayedSortDesc` persist via
  `a.saveSetting(...)`; `undoRecentSort`/`undoTopPlayedSort` persist the
  reset to default. `applyRecentSort`/`applyTopPlayedSort` stay pure.
- `internal/tui/duplicates.go`: `handleDuplicatesSort` / `handleDuplicatesSortDesc`
  persist; `openDuplicatesOverlay` keeps the restored `dupSort`/`dupSortDesc`
  and rebuilds display; the `closeOverlay` arm that resets recent/top-played/
  duplicates sort must restore **to the persisted preference** instead of
  default (since close no longer changes the preference at all, just drop the
  reset logic in the `overlayRecent` / `overlayTopPlayed` / `overlayDuplicates`
  branches of `closeOverlay` while still clearing day windows/filters/undo).
- Loaded/reloaded data: in `update.go` `recentLoadedMsg` handler after setting
  `recentTracks`/`recentTimes`, call `applyRecentSort(a.recentSort)` when not
  default (or `restoreRecentDefaultOrder` when default with desc handled by
  `applyRecentSort`); `topPlayedLoadedMsg` handler calls
  `applyTopPlayedSort(a.tpSort)`. `openDuplicatesOverlay` calls
  `rebuildDuplicatesDisplay()` (which applies `dupSort`/`dupSortDesc`).
- Undo snapshots (`undoOverlaySort`) keep their semantics: restore order and
  reset sort to default, saving the default values.
- Edge cases: `.golden` snapshots unaffected (defaults stay default).
