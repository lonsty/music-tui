# Copy track path from the info overlay and fullscreen player

## Why

The `y` (`library.copy_path`) copy-path action writes the selected track's file
path to the clipboard as an OSC 52 sequence. It is bound in the track lists
and data overlays but not in the track-info overlay (`i`, opened over any
list) or the fullscreen player (`f`), where users most often want to copy the
path of the track they are looking at. The info overlay already resolves its
target track through `infoTarget`, so the copy result has a clear source.

## What Changes

- Bind `library.copy_path` (`y`) in `overlay.info` and `fullscreen` scopes in
  addition to the existing surfaces; the info overlay copies the track it
  describes (its pinned `infoOverlayTrackID`), the fullscreen player copies
  the currently playing track.
- Add tests covering key resolution in both scopes, clipboard output for the
  info overlay target, fullscreen track, and empty-path/missing-track
  feedback; regenerate the README key tables and golden help snapshots.
- Spec delta in `keybinding-system` (MODIFIED 复制曲目路径 with the added
  scopes and scenarios), README feature row, CHANGELOG and tests.
