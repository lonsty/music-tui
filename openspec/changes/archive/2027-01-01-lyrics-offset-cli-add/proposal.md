# CLI lyrics offset relative adjustment

## Why

The CLI can set a lyrics offset to an absolute value in milliseconds
(`--lyrics-offset` with `--offset-ms`) and list/remove offsets, but adjusting
an existing offset by a relative delta (like TUI `[` / `]` ±0.5 s or the
stored value) requires computing the absolute value by hand, and there is no
way to nudge offsets for a batch of tracks without reading them first.

## What Changes

- New repeatable `--lyrics-offset-adjust <毫秒>`? Simpler: new flag
  `--adjust-lyrics-offsets <毫秒>`? Hmm.
  Better keep symmetry: add `--lyrics-offset-add <ms>` modifier that applies
  to the existing offset-setting modes (`--lyrics-offset`,
  `--lyrics-offset-search`, `--lyrics-offset-playlist`): the target offset
  becomes `current + delta`, clamped to ±30000 ms, instead of `--offset-ms`.
  `--lyrics-offset-add` conflicts with `--offset-ms`; both require one of
  the three offset-setting modes.
- README, CHANGELOG, spec, tests.
