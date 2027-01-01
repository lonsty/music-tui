# Design

- `internal/tui` exposes read-only effective-value helpers (no state change):
  `EffectiveSeekStepSec(raw string) int`, `EffectiveVolumeStep(raw string) float64`,
  `EffectiveRecentPlaysLimit(raw string) int`, `EffectivePlaybackSpeed(raw string) float64`
  wrapping existing parse functions.
- `cli_history.go`: `sessionSummary` gains `Speed float64`, `SeekStepSec int`,
  `VolumeStep float64`, `RecentPlaysLimit int`; `resolveSession` reads
  `KeyPlaybackSpeed`, `KeySeekStep`, `KeyVolumeStep`, `KeyRecentPlaysLimit` via
  those helpers (missing keys use defaults).  `sessionJSON` mirrors with
  json tags `speed`, `seek_step_ms`, `volume_step`, `recent_plays_limit`.
  Text output lines: `Speed: 1.00x`, `Seek step: 5s`, `Volume step: 0.10`,
  `Recent plays limit: 5` after `Volume: ...`.
