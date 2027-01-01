# Design

- `internal/tui/volume_step.go`: `volumeStepPresets = [...]float64{0.05, 0.1, 0.15, 0.2, 0.25}`;
  atomic int64 storing hundredths (5..25; 0 = default 10 → 0.10);
  `ActiveVolumeStep() float64`; `setVolumeStep(v)`; `volumeStepKey(v)`
  ("%.2f"); `parseVolumeStep(s)` (invalid → 0.1; clamp to [0.01, 0.5]);
  `volumeStepLabel(v)` ("15%"); `cycleVolumeStep(now)`.
- `store.KeyVolumeStep = "volume_step"`.
- `model.go` settingsFieldVolumeStep/settingsRowVolumeStep after SeekStep;
  overlays row; keys_settings case; new_app/app persist-restore; keys.go
  volume actions use `ActiveVolumeStep()`.
- Existing `volumeStep` const stays for tests, equal to default.
