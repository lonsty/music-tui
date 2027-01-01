# Design

## Audio DSP

`internal/audio/eq.go`:

- `EQMaxGainDB = 6.0`, `clampEQ(dB)` (NaN/Inf → 0, clamp ±6).
- `eqPresetGains` is stored on the Player as three floats (`eqLow`, `eqMid`,
  `eqHigh`), protected by `p.mu`.
- `eqProcessor` beep.Streamer wrapping `beep.Streamer`: holds three RBJ
  biquad filter sections per channel (low shelf f0=200 Hz, peaking f0=1 kHz
  Q=1, high shelf f0=4 kHz, slope S=0.7, fs=defaultSampleRate 44100).
  Coefficients recomputed when gains change (under a `sync.Mutex` /
  atomic pointer swap of coefficient snapshot to avoid data races with the
  speaker callback).
- `SetEQ(low, mid, high)` stores clamped gains; when an active processor
  exists it updates its target gains. `EQ()` returns the stored gains.
- In `playAt` and `CrossfadeToSource`, chain: `retro -> eq -> ctrl -> vol`;
  store `p.eq = eq` alongside `p.retro`, clear in `stopCurrent`.

## TUI

- `internal/tui/eq.go`: enum `eqPreset` (flat, bass, treble, vocal, rock,
  count), names/labels, `ActiveEQPreset()`, `setEQPreset(p)` atomic,
  `eqPresetKey/parseEQPreset/eqPresetDisplayLabel`,
  `applyEQToPlayer(player)` called on play commands and preset change.
- `store.KeyEQPreset = "eq_preset"` with `ValEQFlat/...`.
- settings field `settingsFieldEQ` / row `settingsRowEQ` after resume memory;
  `keys_settings.go` cycles, persists, applies to player, status
  `EQ: <label>`. `applyGlobalPrefs`/`saveSession` include `eq_preset`.
