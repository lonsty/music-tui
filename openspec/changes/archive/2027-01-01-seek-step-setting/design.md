# Design

- `internal/tui/seek_step.go`: `seekStepPresets = [...]int{1, 5, 10, 15, 30, 60}`;
  atomic `activeSeekStep int64` (seconds); `ActiveSeekStep() time.Duration`
  (defaults to 5s when unset/invalid); `setSeekStep(d)`; `seekStepKey(d)
  string` ("%d"); `parseSeekStep(s string) time.Duration` (falls back 5s,
  unknown values allowed? clamp to >=1s); `seekStepLabel(d) string` ("15s");
  `cycleSeekStep(now)` advances to next preset, sets, status notice.
- `internal/store/settings_keys.go`: `KeySeekStep = "seek_step"`.
- `internal/tui/model.go`: `settingsFieldSeekStep` before `settingsFieldCount`,
  `settingsRowSeekStep` appended to plan after EQ; rows switch case.
- `internal/tui/render_overlays.go`: field row after EQ.
- `internal/tui/keys_settings.go`: case cycles, persists.
- `internal/tui/keys.go`: `actionSeekBack/Forward` use
  `-ActiveSeekStep()`/`+ActiveSeekStep()`.
- `internal/tui/new_app.go`: `applyGlobalPrefsMap` parses `KeySeekStep`;
  `saveSession` writes it.
