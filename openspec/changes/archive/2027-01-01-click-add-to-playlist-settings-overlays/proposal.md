# Click songs in the add-to-playlist overlay and fields in the settings overlay

## Why

Mouse left-click row selection already covers the lists and five data
overlays, but two scrollable overlays that users open constantly still ignore
left clicks: the add-to-playlist picker (`a`) and the settings overlay (`,`).
Clicking a playlist name in the picker or a settings field does nothing today,
even though both overlays already render cursor rows and support `j`/`k` and
the mouse wheel.

## What Changes

- Record the visible playlist-row rectangle of the add-to-playlist picker
  (`overlayAddToPlaylist`, including its `/` search state) while rendering, and
  route a left click on a visible playlist row to `ovlPlCursor` (clamped by
  the existing filter-aware length). The create-new-playlist prompt, title,
  search input, divider, footer and border clicks stay ignored.
- Record the visible body-row window of the settings overlay (`overlaySettings`
  while a field is active) and map the clicked body row to the settings field on
  that row, both in the unfiltered list and in the `/` filtered list. Only rows
  that are actual fields select; section headers, blanks and hints are
  ignored.
- Click recording is skipped while the settings overlay is in inline text
  editing mode (`Enter` on Directory / Options).
- Spec deltas in `keybinding-system` (MODIFIED 鼠标左键点击选择行), README
  mouse feature row, CHANGELOG and tests covering: picker row selection with
  and without a filter, picker chrome ignored, settings unfiltered field click
  (including scrolling), filtered settings click, settings section/blank
  ignored, inline edit ignored, and wheel/right-button behaviour unchanged.
