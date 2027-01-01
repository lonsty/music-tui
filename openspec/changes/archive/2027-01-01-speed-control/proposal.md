# Playback speed control

## Why

Users want to speed up or slow down podcasts/long tracks and slow sections
without changing pitch? (pitch changes with resampling, documented as speed
multiplier). Mature players expose a global speed toggle.

## What Changes

- Global keys `}` (faster +0.1x), `{` (slower -0.1x), `|` (reset 1.0x),
  clamped to 0.5x–2.0x, live on the active stream via resampler ratio,
  persisted as `playback_speed`, restored at startup, status notice
  `Speed 1.2x`.
- Position/Duration/Seek remain in track time.
- README global key table, generated key tables, specs, tests.
