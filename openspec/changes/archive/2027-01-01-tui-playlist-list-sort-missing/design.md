# Design

- `internal/tui/state.go`: add `playlistListSortMissing` before
  `playlistListSortOrderCount`; extend `parsePlaylistListSort`,
  `playlistListSortValue` and `playlistListSortLabel`.
- `internal/tui/keys_playlist.go`: `playlistListSortKey` maps
  `playlistListSortMissing` → `"missing"`; `sortPlaylistSlice` adds
  `case "missing": sort.SliceStable(... pls[i].MissingCount > pls[j].MissingCount)`.
  The overlay display order already routes through `sortPlaylistSlice` so
  the add-to-playlist overlay cycle picks up the new field automatically.
- `internal/tui/i18n.go`: `sort_playlist_missing` ("Missing" / "缺失").
- `internal/tui/persist_sort_prefs_test.go` round-trip list, existing cycle
  tests (4 → 5 presses, 3 → 4 overlay presses), new tests for missing sort
  at list level and overlay level including desc.
