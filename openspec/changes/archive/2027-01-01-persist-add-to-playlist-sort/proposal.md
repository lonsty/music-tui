# Persist the add-to-playlist overlay sort order

## Why

Every other sortable surface in the TUI remembers how the user sorted it:
the Local library, playlist tracks, playlist list, queue, recently played,
most played and duplicate report all persist their sort field and direction.
The add-to-playlist picker (`a`) is the last one that resets to manual order
every time it opens, forcing users with many playlists to re-sort and
reverse it on every add.

## What Changes

- Persist the picker's own sort field (`o`), descending flag (`O`) and
  reverse flag (`V`) in settings keys `add_to_playlist_sort`,
  `add_to_playlist_sort_desc` and `add_to_playlist_rev` (invalid or missing
  values fall back to manual order); the picker still only changes its own
  display and never rewrites the saved playlist list order.
- Restore the saved sort when the picker opens, keeping the cursor on the
  first row and preserving any active `/` filter; the Local, playlist-list
  and other overlay sort preferences remain independent.
- Spec deltas in `playlist-management` (MODIFIED 添加到歌单浮层排序与反转,
  replacing the reopen-reset scenario with persistence and adding a restore
  scenario) and a feature-row note in README, CHANGELOG and tests covering
  toggle persistence, reopen restore, invalid value fallback and
  independence from the playlist-list sort settings.
