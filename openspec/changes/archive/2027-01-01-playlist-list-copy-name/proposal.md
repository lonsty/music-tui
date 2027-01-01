# Copy playlist name in the playlist list

## Why

In the playlist list (`Tab` on Playlists) `y` is currently listed in the
README as "复制歌单" / copy playlist — a duplicate-playlist action — while in
track lists `y` copies the track path to the clipboard. There is no quick way
to copy a playlist's name (e.g. to paste into a CLI command such as
`--export-playlist <name>`).

## What Changes

- In the playlist list scope, `Ctrl+Y` copies the selected playlist's name to
  the clipboard via OSC 52 (same mechanism as track-path copy) and shows
  `Copied playlist: <name>`; the existing `y` duplicate-playlist binding is
  unchanged.
- README playlist-list row, CHANGELOG, specs, tests.
