# Playlist list sort by missing count / favorites

## Why

`--sort-playlists --sort-by` and `--list-playlists[-json]` accept name /
tracks / duration / added, but the playlist list already shows a
`· N missing` hint and the playlist JSON exposes `favorites` and `missing`.
Users who want to find playlists with missing files (to fix paths) or sort
by missing count cannot do it from the CLI.  The TUI playlist list also has
no way to surface missing playlists first.

## What Changes

- `--sort-by` for `--list-playlists[-json]` and `--sort-playlists` gains
  `missing` (missing-track count descending, ties keep display order) and
  `favorites` (missing count descending? no — missing count ascending so
  clean playlists come first; Favorites stays first).  Actually two fields:
  - `missing`: number of missing tracks descending.
  - `added`: already exists (ascending creation time).
- Completion candidate lists, help usage text, README CLI rows, spec delta,
  tests.
