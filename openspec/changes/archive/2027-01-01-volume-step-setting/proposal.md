# Configurable volume step setting

## Why

Volume changes by a hard-coded 0.1 per key press (`+`/`-`, media keys 11/12
and mute). Users on coarse or sensitive speakers often want smaller or
larger steps, matching the configurable seek-step setting.

## What Changes

- New settings field `Volume step` cycling 0.05 / 0.10 / 0.15 / 0.20 / 0.25,
  persisted as `volume_step` (decimal string; missing/invalid → 0.10),
  applied live to volume keys via a process-wide atomic getter, with status
  notice `Volume step: 15%`.
- README settings feature row, CHANGELOG, specs, tests.
