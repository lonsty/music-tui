# Mouse click selects rows in the focused list/overlay

## Why

Mouse wheel scrolling is supported, but clicking in a list does nothing.
Users coming from other terminal music players (ncmpcpp, ranger, lazygit,
btop) expect a left-click to move the cursor to the clicked row so they can
then press Enter or a shortcut.  Wheel-only support feels half-done.

## What Changes

- `tea.WithMouseCellMotion()` already reports press/release events; extend
  `handleMouse` so a left-button press inside the currently focused list or
  overlay body moves the selection to the clicked data row (using the same
  rendering offset math as the wheel/footer layout: overlay top padding,
  title rows, scroll offset `ovlScrollRow`, visible row height).
- When the click lands on Chrome (header/footer/divider) or outside rows,
  nothing changes.  Other buttons and motion stay ignored.
- Covered surfaces: Local track list, grouped list (albums/artists/genres),
  playlist tracks, playlist list, queue/recent/top-played/duplicates/
  listening-stats overlays.  Settings overlay clicks are ignored.
- Spec deltas (keybinding-system mouse requirement + app-shell mouse
  requirement), README mouse row, CHANGELOG, tests.
