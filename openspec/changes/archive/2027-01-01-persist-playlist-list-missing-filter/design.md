# Design

- New key constant `store.KeyPlaylistListMissingOnly =
  "playlist_list_missing_only"` using the shared `ValFavoritesOnlyYes` /
  `ValFavoritesOnlyNo` values.
- `restoredPrefs` gains `plListMissingOnly bool`, restored from the settings
  map loaded by `restorePreferences` (key added to the batched `GetSettings`
  list) and seeded into `PlaylistState.plListMissingOnly` in `new_app.go`.
- `togglePlaylistListMissingFilter` saves `1` / `0`; `clearPlaylistListMissingFilter`
  and `clearPlaylistListSearch` write `0` when the filter was on; the `Esc`
  cascade in `handlePlaylistListAction` goes through those helpers.
- On startup with the filter on, `rebuildPlaylistListFilter` already runs in
  the existing playlist reload path (list refresh after load uses
  `refreshPlaylistListFilter`), so the list shows only playlists with missing
  tracks without touching the playlist data.
- The Local `favorites_only`, playlist `playlist_favorites_only` and the
  playlist-list sort keys remain independent.
