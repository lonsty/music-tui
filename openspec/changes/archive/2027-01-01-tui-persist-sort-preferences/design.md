# Design

- New settings keys in `internal/store/settings_keys.go`:
  `KeyPlaylistSortOrder = "playlist_sort_order"`,
  `KeyPlaylistSortDesc = "playlist_sort_desc"`,
  `KeyQueueSortOrder = "queue_sort_order"`,
  `KeyQueueSortDesc = "queue_sort_desc"`,
  `KeyPlaylistListSort = "playlist_list_sort"`,
  `KeyPlaylistListSortDesc = "playlist_list_sort_desc"`.
- Snapshot the sort preferences on the in-process global prefs pattern or on
  `App` restore (`restorePreferencesMap` + `restoredPrefs`) like `sort_order`
  / `sort_desc`:
  - `restoredPrefs` gains `plSortOrder`, `plSortDesc`, `queueSortOrder`,
    `queueSortDesc`, `plListSort`, `plListSortDesc`.
  - `restorePreferences` batches the six new keys; `NewApp` seeds
    `LibraryState`/`QueueState`/`PlaylistState` fields.
  - Parse helpers: `library.ParseSortOrder` (unknown → `SortArtistAlbum`);
    `parsePlaylistListSort` mapping `default`/empty, `name`, `tracks`,
    `duration`, `added` (unknown → default).
- Writes via `a.saveSetting(...)` in the three handlers when the field,
  direction or cycle position changes:
  - `context_playlist.go` `actionPlaylistSort` / `actionPlaylistSortDesc`;
  - `queue.go` `actionQueueSort` / `actionQueueSortDesc`;
  - `keys_playlist.go` `sortPlaylistList` / `togglePlaylistListSortDesc` /
    `applyPlaylistListSort`.
- Desc values reuse `store.ValSortDescYes` / `store.ValSortDescNo`.
- Undo (`u`) restores the playlist/queue order but not the remembered sort
  field preference (matching the existing local-library behaviour).
- Tests: `internal/tui/persist_sort_prefs_test.go` covering save on cycle,
  restore into a fresh app from a real store, invalid values fall back,
  `O` toggle direction after restore, and the playlist-list cycle position
  after restore.
