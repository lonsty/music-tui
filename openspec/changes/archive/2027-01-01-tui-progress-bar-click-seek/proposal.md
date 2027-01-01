# Click the playback progress bar to seek

## Why

The TUI already supports mouse wheel scrolling, left-click row selection and
clicking fullscreen lyric lines to pin/seek, but the playback progress bar in
the mini player, the mini lyrics panel and the fullscreen player is still
display-only. Mature players let users click anywhere on the progress bar to
jump there; keyboard `<` / `>` only steps by the configured seek step.

## What Changes

- Record the terminal rectangle of the playback progress bar while rendering
  the mini player, the mini lyrics panel (direct and legacy paths) and the
  fullscreen player (direct and legacy paths).
- Left-clicking inside the bar maps the clicked column (cell centre) to a
  fraction of the bar width and seeks to `fraction × duration`, clamped to
  `[0, duration]`, keeping the current play/pause state and reusing the
  existing seek status feedback.
- Clicks outside the bar columns/row, with an unknown duration, without a
  player, or while an overlay is open are ignored.
- Spec delta in `keybinding-system` (ADDED requirement 鼠标点击进度条跳转),
  README feature row, CHANGELOG and tests.
