# Filter the playlist list to playlists with missing tracks

## Why

Playlists display a `· N missing` suffix and the playlist list can now be
sorted by missing count, but there is no quick way to narrow the list down to
the broken playlists when cleaning up a large library. The TUI queue overlay
already offers a one-key hide-skipped filter (`M`); the playlist list should
offer the equivalent for missing tracks.

## What Changes

- New playlist-list-scope action `playlist.list_filter_missing` bound to `M`:
  toggles a session-only "missing only" filter that restricts the playlist
  list to playlists with `MissingCount > 0` (Favorites included when it has
  missing rows). It combines with the `/` name filter (AND), shows a header
  chip naming the `M` key while active, and shows a localized status message
  with the number of visible playlists / hidden ones when nothing matches.
- `Esc` clears the name query first if present, otherwise clears the missing
  filter (extending `playlistListFilterVisible`), matching the queue overlay
  behaviour. Opening a playlist, creating/renaming/deleting, sorting and
  moving keep working on the filtered rows; after any playlist reload the
  filter is recomputed and the cursor stays on the selected playlist when it
  is still visible.
- `X` (remove missing rows) and `o` sort operate on the selected filtered
  playlist as before.
- Spec delta in `playlist-management`, README feature row and CHANGELOG; tests
  for toggling, combining with `/`, Esc precedence, reload and cursor clamp.

## Out of scope

The add-to-playlist overlay's sort/filter is unchanged.
