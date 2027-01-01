# Click a lyric line in fullscreen to pin or seek it

## Why

The fullscreen player's lyrics panel supports manual browsing with ↑/↓ (or
j/k), pinning a line at the centre, and Enter to seek playback to it. The
mouse already selects data rows in lists and overlays (left click sets the
cursor to the clicked row); the lyrics panel is the one selectable surface
that ignores clicks. Mature players let users click a lyric line to jump or
pin it.

## What Changes

- Record a hit region for the fullscreen synced-lyrics panel during render
  (same `hitRegion` mechanism as lists/overlays): the visible lyric rows map
  to line indices `centerIdx + (row - centerRow)`; clicking a visible line
  left-button moves the browse cursor (`browseCenterIdx`) to that line,
  entering browse mode and resetting the browse timer exactly like ↑/↓; a
  second left click on the same line (already the browse cursor) seeks
  playback to it like Enter (`actionSeekLine`). Clicks on the header, divider,
  border, player panel, empty/plain-unsynced lyrics or outside the lyrics rows
  are ignored.
- Only active while the fullscreen view is shown with no overlay open and the
  lyrics panel visible; the existing overlay hit regions keep priority.
- keybinding-system spec mouse requirement updated; README mouse row and
  CHANGELOG; tests for click-to-pin and click-again-to-seek.
