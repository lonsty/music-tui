# Deduplicate every playlist from the playlist list

## Why

The CLI already offers `--dedupe-playlist <name>` and `--dedupe-all-playlists`
(same duplicate-identity rule as the TUI `playlist.dedupe` inside a playlist:
lower-cased artist / album / title, keep the highest-quality copy, first on
ties). In the TUI the `D` (`playlist.dedupe`) action only works inside one
playlist's track list; from the playlist list there is no way to dedupe all
playlists in one step.

## What Changes

- Bind `playlist.list_dedupe_all` to `D` in the `playlist.list` scope
  (previously unbound there). Triggering it deduplicates every playlist
  (including the built-in Favorites) using the same identity/quality rule as
  `playlist.dedupe` and `--dedupe-all-playlists`, rewriting each changed
  playlist's order in the store and refreshing the cached playlist list
  (track counts).
- Show a localized status message (`Deduplicated N playlists: removed M
  tracks`, singular/plural handled by the template) after the refresh; when
  no playlist has duplicates show a localized no-duplicates message.
- A 5-second `playlist.undo` snapshot restores every changed playlist to its
  previous track order (consumes the existing playlist-list undo slot; `u`
  in the playlist list restores all deduplicated playlists in order).
- Spec deltas in `playlist-management` (ADDED requirement 歌单列表全部去重) and
  `keybinding-system` (ADDED requirement 歌单列表去重键位), README key table
  via `go generate` (help golden refreshed), feature row, CHANGELOG and tests.
