# Mouse wheel scrolling

## Why

Mature terminal music players let the user scroll lists and overlays with the
mouse wheel. The program currently runs without mouse support, so the wheel
falls back to unbound keys or terminal selection.

## What Changes

- Enable terminal mouse reporting (`tea.WithMouseCellMotion`) in the TUI entry
  point; the wheel emits `tea.MouseWheelUp` / `tea.MouseWheelDown`.
- Handle wheel events by translating them to the existing list/overlay
  navigation actions in the active scope (track lists, group views, playlist
  list/tracks, queue/recent/top-played/duplicates/listening-stats/help/info/
  settings overlays, add-to-playlist overlay, fullscreen lyrics browse).
  Three lines per wheel notch, clamped to the same bounds as `j`/`k`.
- All other mouse buttons/motion are ignored. README, specs, tests.
