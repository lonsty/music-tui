# Design

- The overlay currently keeps `ovlPlaylists []store.Playlist` (snapshot) and
  `ovlPlFiltered []int`. Add state `ovlSortOrder library.SortOrder` (0 =
  playlist list manual order), `ovlSortDesc bool`.
- Open path (`openAddToPlaylistOverlay`) resets `ovlSortOrder = 0` and
  `ovlSortDesc = false` before snapshotting; snapshot is the playlists
  returned by the store/list helper sorted via the same helper used by the
  playlist list (`sortPlaylistsByOrder`-equivalent; reuse existing functions
  in keys_playlist.go / playlist_list_sort.go — locate them and share).
- `handleAddToPlaylistAction` adds cases for `actionCycleSort`,
  `actionCycleSortDesc`, `actionPlaylistReverse` (or whichever action IDs
  the playlist list uses for o/O/V) when the overlay scope is active. The
  keymap bindings for these actions must add `scopeOverlayAddList`.
- Ordering: after filter rebuild via `refreshOvlPlaylistFilter`, sort the
  filtered indices by the selected field comparing the corresponding
  `ovlPlaylists` entries (`Playlist.Name`, `TrackCount`, `DurationMs`,
  `AddedAt`), descending when `ovlSortDesc`; Favorites stays first only for
  manual ascending order to match the playlist list behaviour.
- Title chip: append `" · " + T("sort_status")` style label — check how the
  playlist list renders its sort chip and reuse its label helper.
