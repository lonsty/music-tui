# Click lyric lines in the mini lyrics panel

## Why

The fullscreen player already lets users left-click a visible synced lyric
line to pin the browse cursor there, and click it again to seek. The mini
lyrics panel in the right-hand side of the normal view renders the same
scrolling lyric list with the same follow/browse rules, but clicking it does
nothing. Bring the mini lyrics panel to parity.

## What Changes

- Record the visible synced lyric-line rectangle of the mini lyrics panel
  while rendering it (direct and legacy paths), in terminal cell coordinates,
  using the same first-line/centre formula as the fullscreen lyrics panel.
- Left-clicking a visible lyric line in the mini lyrics panel (normal view,
  lyrics right-panel mode, no overlay, synced lyrics loaded) pins the lyric
  browse cursor to that line; clicking the pinned line again seeks playback
  to that line's timestamp and returns to follow mode, reusing the existing
  lyric click handler.
- Clicks on the panel title, divider, borders, progress bar, cover/player
  panel, unsynced lyrics or while an overlay is open stay ignored.
- Spec delta in `keybinding-system` (MODIFIED 鼠标左键点击选择行), README
  mouse feature row, CHANGELOG and tests.
