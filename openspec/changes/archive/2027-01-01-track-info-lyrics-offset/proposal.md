# Show saved lyrics offset in track info

## Why

`--lyrics-offset` / TUI `[` / `]` persist per-track lyrics offsets under
`lyrics_offset.<id>`, and the fullscreen status badge shows them only while
that track is playing with synced lyrics. The track-info overlay (`i`) and
CLI `--track-info` / `--track-info-json` don't show the stored offset, so
it's hard to audit which tracks have offsets.

## What Changes

- Track-info overlay (`i`) shows a `Lyrics offset` row (formatted `+0.5s` /
  `-1.0s`, omitted when zero/unset) alongside the other stat rows.
- `--track-info` prints `Lyrics offset: +0.5s` when nonzero;
  `--track-info-json` adds `lyrics_offset_ms` (int, 0 when unset).
- README/CHANGELOG/specs/tests; reuse `formatLyricsOffsetBadge`-like helper.
