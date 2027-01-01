# Design

- `internal/tui/mouse_click.go`: add `hitFullscreenLyrics` hitKind. Add fields
  to `hitRegion`? Existing hitRegion maps `row := h.start + (y - h.rowTop)`
  to a logical index; for lyrics the logical index is the lyric line index,
  so `start = centerIdx - centerRow + offsetTop`… simpler: reuse `start` as
  the lyric line index of the first visible row (may be negative) and
  `total = len(lines)`; `handleLeftClick` currently rejects `row < 0 ||
  row >= total`, which is fine because clicks outside lines are ignored.
  Store `rowTop` = terminal Y of the first rendered lyric row and `rowEnd` =
  `rowTop + visibleRows`; `start` = line index of the first visible row.
- Geometry: fullscreen body layout: `topPad` (0) + left panel (outer width
  `fullPlayerOuterW`, inner height `fullBodyH`) joined with right lyrics panel
  of outer width `fullLyricsOuterW`. Lyrics block content: header line 1
  (title), line 2 (divider), then `lyricsH = innerH - 2` content rows; the
  block is wrapped in `renderPanelBorderBlock` → 1 top border row, 1 top
  padding? `stylePanelBorder` has only a rounded border (no Padding set in
  stylePanelBorder; renderPanelBorderBlock fills innerH rows with border top
  and bottom → text starts at row 1 of the block). So the first lyrics content
  row is at terminal y = topPad + 1 (top border) + 2 (header+divider) = 3,
  x0 = fullPlayerOuterW + 1 (left border) + 1 (padding? none) → x0 =
  fullPlayerOuterW + 1, x1 = fullPlayerOuterW + fullLyricsOuterW - 2.
  Verify against renderFullscreen joining blocks directly with no gaps and
  status bar below. Record the region in `renderFullLyricsBlock` when
  `a.activeOvl == overlayNone && a.synced && len(a.lines) > 0 && !isPlain`
  (renderLyricsScroll path only; plain unsynced lyrics have no cursor).
- `handleLeftClick` case `hitFullscreenLyrics`: `line := h.start + (y - h.rowTop)`;
  if `line == a.browseCenterIdx && line == a.browseLineAtCursor()` → seek to
  that line (same as actionSeekLine: `lyricSeekTarget(a.lines[line], a.offset)`,
  clear browse mode, cmdSeekAndResume); else set `a.browseCenterIdx = line`,
  `a.browseTicks = 0`, `a.browseExpired = false`.
  Since `handleLeftClick` signature returns nothing currently, change it to
  return `tea.Cmd` and have `handleMouse` return that cmd (handleMouse already
  returns `(tea.Model, tea.Cmd)`? check).
- Need to check handleMouse signature and overlay priority: renderUnclipped
  resets frameHit; overlay render sets its own hit kind; fullscreen render
  sets `hitFullscreenLyrics` only when no overlay is open (renderFullscreen is
  what draws; ensure renderFullLyricsBlock only records when activeOvl ==
  overlayNone). Also fullscreen lyrics browsing cursor can be hovered from
  `browseCenterIdx`/follow mode; click on the active line in follow mode pins
  it (not seek) — second click seeks.
