# Design

- Renderers record the visible data-row rectangle of the focused surface into
  `App.frameHit` (`hitRegion`: x0/x1 inner columns, rowTop/rowEnd terminal Y,
  logical `start` row, `total` rows).  `renderUnclippedWidthSafe` resets it
  each frame; only surfaces that actually draw rows set it.
  - `renderSharedTrackList` (Local + Playlist tracks) records
    `topPad + tabBarH + borderH/2 + headerLines` as the first body row using
    its own `visibleWindow` start/end and `ctx.HitKind`.
  - `renderGroupList` and `renderPlaylistListLevel` / `renderAddTrackResults`
    record the same geometry with their header (and inline input) rows.
  - `renderScrollableOverlayLazy` records the centred overlay box geometry it
    already computes (`boxW`, `boxRows`, vertical centring) plus
    title rows, clamped scroll offset and visible window for queue / recent /
    top-played / duplicates / listening-stats overlays.
- `handleMouse` in `internal/tui/mouse.go`: wheel unchanged; `MouseButtonLeft`
  with `MouseActionPress` calls `handleLeftClick(x, y)` in `mouse_click.go`.
- `handleLeftClick` rejects points outside the recorded rectangle, maps the
  terminal Y to `row = start + (y - rowTop)`, and assigns the surface cursor
  (with its existing marquee / keep-visible sync).  Listening stats maps the
  body row back to `lsCursor`, skipping summary rows and section headings.
- Spec updates: `keybinding-system` adds the left-click requirement and
  relaxes the wheel requirement's "ignore other buttons" clause;
  `app-shell`'s mouse strategy requirement is modified accordingly.
- Tests render a frame (`View`) then send synthetic `MouseMsg` presses and
  check cursor changes per surface, chrome/outside clicks, scrolled windows,
  non-left buttons and release events.
