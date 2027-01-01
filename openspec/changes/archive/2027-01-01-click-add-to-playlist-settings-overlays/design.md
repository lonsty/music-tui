# Design

- Two new hit kinds on the shared `frameHit` path: `hitOverlayAddList` and
  `hitOverlaySettings`.
- `overlayHitKind()` maps `overlayAddToPlaylist`, `overlayAddToPlaylistSearch`
  to `hitOverlayAddList` (only when `!overlayCreating`; the create prompt stays
  click-less) and `overlaySettings`, `overlaySettingsSearch` to
  `hitOverlaySettings`.
- The add-to-playlist picker already renders via `renderScrollableOverlayLazy`
  in both normal and search states, so the shared hit-region recording in that
  helper covers it with no renderer change. `handleLeftClick` sets
  `a.ovlPlCursor = row` and calls `a.keepOvlCursorVisible()`.
- The settings overlay renders fixed body rows (`settingsBodyPlan` when
  unfiltered, or the filtered field list with section headers and blank rows
  when `settingsQuery` is set). It needs the exact list of selectable body
  rows: build `settingsClickRows()` returning, per rendered body row index, the
  settings field (or `-1`) and pass a resolver to a new
  `renderScrollableOverlayLazyHit` variant (or set the region explicitly in
  `renderSettingsOverlay` after computing the body rows) so the shared scroll
  window applies. Click maps the visible row to the field and updates
  `settingsActive` with `ovlScrollRow = settingsFieldRows()[f]` (existing
  navigation already sets that) — reusing `settingsSyncActiveToFilter` is not
  needed because the row already comes from the active filter.
- Settings overlay rendering already lays out its body with the shared scroll
  helper; recording is skipped while `a.settingsEditing` is true and in the
  filtered-empty state (no field rows).
- Clicks on chrome (section labels, blanks, hints, title, divider, footer,
  border) hit rows whose resolver returns -1, leaving state unchanged.
