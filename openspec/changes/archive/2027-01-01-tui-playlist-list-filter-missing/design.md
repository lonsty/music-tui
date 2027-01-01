# Design

- State (`PlaylistState`): add `plListMissingOnly bool` (session only, like
  `plFavoritesOnly` on the track level).
- `playlistListFilterVisible()` returns `a.plListQuery != "" ||
  a.plListMissingOnly`. `applyPlaylistListFilter` / `refreshPlaylistListFilter`
  both apply the missing predicate before/after the name matcher:
  a playlist passes when `(!missingOnly || pl.MissingCount > 0)` AND
  `(query == "" || playlistNameMatches(...))`. When the result would be the
  full list in the original order (`query == "" && !missingOnly`) keep
  `plListFiltered = nil` and restore the anchored cursor as today.
- New action `actionPlaylistListFilterMissing = "playlist.list_filter_missing"`
  in keymap (playlist.list scope, key `M`, group Object, rank 35). Handler
  toggles the flag, recomputes the filter keeping the selected playlist when
  visible, clamps the cursor, syncs the row marquee, sets a 2s status message
  (`playlist_missing_filter_on` with count, `playlist_missing_filter_off`, and
  a no-missing notice when toggling on with zero matches kept filtered so the
  empty-state explains itself).
- `Esc`: `handlePlaylistListAction` already binds `actionClearFilter` when
  `playlistListFilterVisible()`; clearing runs `clearPlaylistListSearch()`
  first when `plListQuery != ""` (name query), else clears
  `plListMissingOnly` (and `searchInput`). Add a helper
  `clearPlaylistListMissingFilter()`.
- Rendering (`renderPlaylistListLevel`): next to `filterChip` add a
  `missingOnlyChip` (`playlist_missing_only_chip`: `Missing only · [M]`),
  rendered when `plListMissingOnly`; empty-result text reuses the existing
  `playlist_missing_filter_empty` message instead of `no_search_results`
  when no query is active. Right column / marquee widths unchanged.
- i18n EN+ZH: `action_playlist_list_filter_missing`,
  `hint_playlist_missing_filter`, `playlist_missing_only_chip`,
  `playlist_missing_filter_on` (`Showing %d playlists with missing tracks` /
  `仅显示 %d 个含缺失曲目的歌单`), `playlist_missing_filter_off`,
  `playlist_missing_filter_empty` (`No playlists with missing tracks` /
  `没有含缺失曲目的歌单`).
- Tests in `internal/tui/playlist_list_missing_filter_test.go`.
