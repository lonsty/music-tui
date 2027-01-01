# Add missing-count field to the TUI playlist-list sort cycle

## Why

The CLI already accepts `--sort-by missing` for `--list-playlists[-json]`
and `--sort-playlists` (commit 476eee9), and the playlist list displays a
`· N missing` suffix per playlist, but the TUI playlist-list sort cycle
(`o` / `O` on the playlist list level and the add-to-playlist overlay sort)
only offers name → tracks → duration → added. Users who want to spot and
clean broken playlists cannot order the list by missing-track count inside
the TUI, and the two surfaces disagree on the available fields.

## What Changes

- Extend `playlistListSortOrder` with `playlistListSortMissing` after
  `playlistListSortAdded`: the cycle becomes name → tracks → duration →
  added → missing → name. Missing sorts descending by `MissingCount` (ties
  keep order), with `O` reversing it like every other field.
- `sortPlaylistSlice` gains a `missing` case (shared with the CLI
  comparator), `playlistListSortKey` / `playlistListSortValue` /
  `parsePlaylistListSort` / `playlistListSortLabel` map `missing`
  (`sort_playlist_missing`: `Missing` / `缺失`) and the persisted settings
  values round-trip.
- Applies to both the playlist list level (`plListSort`) and the
  add-to-playlist overlay cycle (`ovlSortOrder`, reset to manual on each
  open as before).
- Spec deltas for `playlist-management` (both sort requirements mention the
  new field), `settings-session` (restore scenario continues past
  missing back to name), README feature rows and CHANGELOG; tests.
