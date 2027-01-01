# Design

- New key constant `store.KeyPlaylistFavoritesOnly = "playlist_favorites_only"`
  with values reusing `ValFavoritesOnlyYes` / `ValFavoritesOnlyNo`.
- `restoredPrefs` gains `plFavoritesOnly bool`, restored from the settings map
  loaded by `restorePreferences` (key added to the batch `GetSettings` list),
  passed to the initial `PlaylistState.plFavoritesOnly` in `new_app.go`.
- `togglePlaylistFavoritesOnly` calls `a.saveSetting` with the new values;
  `clearPlaylistSearch` and the inline Esc path in `keys_playlist.go` that
  clears `plFavoritesOnly` also persist `0`.
- `actionOpenPlaylist` keeps `a.plFavoritesOnly` instead of forcing false and
  rebuilds the loaded tracks through the existing `applyPlaylistFilter` path
  after `playlistTracksLoadedMsg` (the filter already consults
  `plFavoritesOnly`, so no extra hook is needed).
- The Local setting (`favorites_only`) and the playlist setting are separate
  keys; toggling one never writes the other.
