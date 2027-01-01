# Playback speed settings field and queue skip count chip

## Why

Playback speed is only controllable through the `}` / `{` / `|` keys and is
invisible in the settings panel, unlike every other playback preference (EQ,
seek step, volume step, recent plays).  Users who open `,` cannot discover or
change it there.

The queue overlay marks skipped rows with `⊘` but gives no summary count, so
users cannot see at a glance how many entries playback will pass over.

## What Changes

- New settings panel field `Speed` / `倍速` after `Recent plays`: `Enter`
  cycles the presets 0.5x / 0.8x / 1.0x / 1.2x / 1.5x / 2.0x (one-decimal
  values compatible with the `}`/`{` 0.1 step), applies immediately to the
  player, persists `playback_speed` and shows the existing speed status
  notice.
- Queue overlay title shows a `⊘ N` chip (dimmed like the total duration)
  whenever the displayed rows contain N skipped entries; hidden when none
  are skipped or the terminal is too narrow.
- README, CHANGELOG, spec deltas, tests.
