# Design

- `internal/tui/update.go`: add `case tea.MouseMsg:` dispatching to
  `a.handleMouse(msg)` which switches on `msg.Button`:
  - WheelDown → `a.mouseScroll(+wheelScrollLines)`; WheelUp → `-wheelScrollLines`.
  - `handleMouse` returns nil cmd for other buttons.
- `internal/tui/mouse.go`: `wheelScrollLines = 3`; `mouseScroll(delta int)`
  resolves the active scope and drives cursor / overlay scroll directly:
  - overlay help/info: adjust `ovlScrollRow` by delta (clamped via existing
    `clampOverlayScroll` if present or recomputed in render; use the same
    bounds as `actionScrollDown/Up` by invoking the existing handler through
    the action path? Simpler: synthesize `runeMsg("j")`/`runeMsg("k")`?
    No: existing keyboard actions are `actionMoveDown/Up` and
    `actionScrollDown/Up`; instead call `a.runAction(scopes, runeMsg("j"), a.dispatchAction)`
    repeated `abs(delta)` times through the normal key pipeline — this
    reuses every scope's clamping/cursor logic and keeps behaviour identical
    to pressing `j`/`k` three times.
- `cmd/music-tui/main.go`: `tea.WithMouseCellMotion()`.
