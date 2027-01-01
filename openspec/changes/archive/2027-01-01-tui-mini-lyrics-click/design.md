# Design

- The mini lyrics panel is drawn by `renderMiniLyrics` via
  `buildMiniLyricsContent` into `renderRightPanel`. Its layout (inner rows):
  1 blank pad row, then `lyricsH` lyric rows (same `h/2` centring as the
  fullscreen panel), then the track info, progress bar, time and controls.
- The builder publishes a panel-relative lyric rectangle with
  `setMiniLyricsHit(relRow=1, lyricsH, innerW, innerH, totalRows)`; the panel
  wrapper centres it vertically with the same `gap - (gap+1)/2` formula used
  by `commitSeekBar` and publishes terminal coordinates into a dedicated
  `frameLyrics` rectangle (kept separate from `frameHit` because the left
  track list still owns that hit region in the normal view).
- `handleLeftClick` checks the progress-bar rectangle first, then
  `frameLyrics` (mini lyrics), then `frameHit`. When the mini lyrics region
  is hit, the visible row maps to `firstLine + (y - rowTop)` where
  `firstLine = centerIdx - lyricsH/2` with `centerIdx` from the shared
  follow/browse rule, and the same `handleLyricLineClick` handles pin/seek.
- Recording is skipped when the panel shows loading/unavailable/unsynced
  lyrics, when the right panel is collapsed or when an overlay is open.
