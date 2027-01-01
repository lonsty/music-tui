# Session summary includes playback speed and step settings

## Why

`--session` / `--session-json` reports volume, play mode, theme and icon set,
but the newer playback settings (speed, seek step, volume step, recent plays
limit) are invisible to scripts.  Showing them lets users inspect and verify
their persisted configuration alongside the session.

## What Changes

- `--session` adds lines for the persisted playback settings when set in the
  settings table, with defaults otherwise:
  `Speed: 1.00x`, `Seek step: 5s`, `Volume step: 0.10` and
  `Recent plays limit: 5` after `Volume`; `--session-json` adds matching
  fields `speed` (number), `seek_step_ms` (number), `volume_step` (number)
  and `recent_plays_limit` (number).
- Values are read with the same parsing/clamping rules as the TUI startup
  restore (`internal/tui` parse helpers exposed as small exported lookups) so
  invalid or out-of-range settings report their effective defaults.
- README session row, CHANGELOG, spec delta, CLI tests.
