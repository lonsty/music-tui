# Settings field for the recent-plays limit

## Why

`recent_plays_limit` (round 645) is only configurable through the CLI
(`--set-setting`). The TUI settings panel should expose it like the other
playback preferences.

## What Changes

- New settings field `Recent plays` cycling 5 / 10 / 15 / 20 (clamped to the
  store bounds 1..20), persisted as `recent_plays_limit`, restored at
  startup, with status notice `Recent plays: 10`.
- Track-info overlay loads up to the active limit; `--track-info` keeps
  reading the persisted setting directly.
- README, CHANGELOG, specs, tests.
