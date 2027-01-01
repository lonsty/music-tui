# Configurable seek step setting

## Why

`<` and `>` seek by a hard-coded 5 seconds. Podcast listeners often want a
larger jump (15/30 s) and album listeners a smaller one (1 s). Mature players
expose a seek-step preference.

## What Changes

- New settings field `Seek step` cycling 1 / 5 / 10 / 15 / 30 / 60 seconds,
  persisted as `seek_step` (seconds string; absent/invalid → 5), applied live
  to `<`/`>`/media seek via a process-wide atomic getter like the EQ/speed
  presets, with status notice `Seek step: 15s`.
- README settings feature row, CHANGELOG, specs and tests.
