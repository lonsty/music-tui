# Design

- Three new constants in `internal/store/settings_keys.go`:
  `KeyAddOvlSort = "add_to_playlist_sort"`, `KeyAddOvlSortDesc =
  "add_to_playlist_sort_desc"`, `KeyAddOvlRev = "add_to_playlist_rev"`.
- `restoredPrefs` gains `ovlSortOrder playlistListSortOrder`, `ovlSortDesc`,
  `ovlSortRev bool`; `restorePreferences` reads all three keys in its batched
  `GetSettings` call (`parsePlaylistListSort` already falls back to default on
  unknown values, `ValSortDescYes` comparison handles the booleans).
- `new_app.go` seeds `OverlayState.ovlSortOrder`, `ovlSortDesc` and
  `ovlSortRev` from the restored preferences.
- `handleAddToPlaylistAction` writes the three keys on `o` / `O` / `V`
  through `a.saveSetting`, mirroring the playlist-list paths.
- `openAddToPlaylistOverlay` no longer resets `ovlSortOrder` / `ovlSortDesc` /
  `ovlSortRev`; it keeps the restored/persisted values. The overlay starts
  with the first row selected after `applyOvlPlaylistSort` in tests via the
  rendered display order; existing tests that rely on the default order are
  updated to reflect the persisted preference explicitly.
