# Design

- `internal/tui/speed.go`: `playbackSpeedPresets = [...]float64{0.5, 0.8, 1.0, 1.2, 1.5, 2.0}`;
  `(a *App) cyclePlaybackSpeedPreset(now time.Time) float64` picks the next
  preset after `ActiveSpeed()` (first preset when the current value is not a
  preset) and delegates to `setSpeed`, which clamps, applies to the player,
  persists `playback_speed` and shows `Speed %.1fx`.
- Settings field `settingsFieldPlaybackSpeed` / `settingsRowPlaybackSpeed`
  appended after `settingsFieldRecentPlays`; rendered in `render_overlays.go`
  with i18n keys `settings_speed_label` / value `%.1fx`; handled in
  `keys_settings.go`.
- `internal/tui/queue_skip.go`: `(a *App) queueSkippedVisibleCount() int`
  counts skipped entries among the currently displayed rows (`queueViewLen`
  through `queueIndexOf`).  `renderQueueOverlay` appends a `⊘ N` label using
  the same width check and dimmed style as the total duration when the count
  is > 0; i18n key `queue_skip_count` = `"⊘ %d"`.
