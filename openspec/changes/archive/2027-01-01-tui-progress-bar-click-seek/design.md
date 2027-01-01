# Design

## Hit geometry

The renderers already publish the visible data-row rectangle (`frameHit`) and
the fullscreen lyrics rectangle in terminal cell coordinates. The progress
bar is part of the player panel chrome, so a second frame-scoped rectangle
(`frameSeek`) is recorded the same way and cleared at the start of each
render.

Builders write into the panel inner content space and do not know the panel's
terminal origin, so they call `setSeekRel(innerW, innerH, relRow, totalRows,
barW)` while writing the bar; the panel wrapper (`renderMiniPlayer`,
`renderMiniLyrics`, `renderFullPlayerBlock`) translates it with
`commitSeekHit(panelLeft, panelTop)`.

Geometry per panel (inner content rows, 0-based):

- fullscreen player: cover rows + blank + title + artist + album +
  optional rating + blank = `rows + 5 + ratingExtra`; total
  `rows + 9 + ratingExtra`; bar width `w - 6`.
- mini player: cover rows + 8; total `rows + 12`; bar width `w - 4`.
- mini lyrics: `lyricsH + 5`; total `lyricsH + 10`; bar width `w - 4`.

Vertical centring inside `innerH` rows follows the same `centerBlock`
formula (`top = (innerH - totalRows) / 2` when taller), horizontal centring
the same `(innerW - barW) / 2` used by `writeCenteredProgressBar`.

## Click behaviour

`handleLeftClick` checks `frameSeek` before `frameHit` (the bar lives in the
player panel, outside row-select and lyric hit regions). Clicking maps
column `rel` to `(rel + 0.5) / barWidth` of the live player duration and
returns `cmdSeekTo(target)`, a new absolute-seek command that clamps the
target and keeps the play/pause state (unlike `cmdSeekAndResume` used for
lyric seek, which resumes playback). Seek results reuse `seekDoneMsg` so the
status bar shows the standard seek feedback. Unknown duration (`<= 0`), a nil
player, clicks outside the bar rectangle, or an open overlay leave state
untouched.
