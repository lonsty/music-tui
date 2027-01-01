# Design

- `internal/audio/player.go`: new fields `resampler *beep.Resampler`,
  `formatSR beep.SampleRate`, `speed float64`; `SetSpeed` clamps to
  [MinSpeed=0.5, MaxSpeed=2.0]; `Speed`. In `playAt` and
  `CrossfadeToSource`, when the source sample rate equals the output rate
  and speed != 1 a resampler is always created with `ResampleRatio(4, speed,
  streamer)`; when base resampling exists its ratio is multiplied by speed
  (since base ratio is old/new). Live `SetSpeed` updates the active resampler
  under `speaker.Lock`. `Position`/`Seek` divide/multiply by speed to stay in
  track time.
- `internal/tui/speed.go`: atomic process-wide speed like EQ preset;
  `ActiveSpeed`, `setActiveSpeed`, `parsePlaybackSpeed`, `applyActiveSpeed`,
  `setSpeed` (sets, applies to player, status, persists), `cycleSpeed`,
  `resetSpeed`, `clampSpeed`; `store.KeyPlaybackSpeed = "playback_speed"`.
- `keys.go` globalAction handles new actions; `applyGlobalPrefsMap` restores
  it; `saveSession` persists; every play path calls `applyActiveSpeed` next
  to `applyActiveEQ`.
