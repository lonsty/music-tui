# Design

`sleepTimerPresets` becomes a struct slice with `duration` and `name`:
`{0, ""}, {15m, ""}, {30m, ""}, {60m, ""}, {90m, ""}, {0, "end_of_track"}`.

- New constant `sleepPresetEndOfTrack = 5`.
- `cycleSleepTimer`: when the next preset is End of track, clear `sleepEnd`
  and set `sleepPresetIdx = sleepPresetEndOfTrack`, status
  `T("sleep_timer_end_of_track_set")`; `sleepTimerActive()` returns true when
  `sleepEnd` is non-zero OR `sleepPresetIdx == sleepPresetEndOfTrack`.
- `sleepTimerChip(now)` returns `" " + T("sleep_timer_chip_end") + " "` for
  End of track.
- `checkSleepTimer` untouched (only deadline presets expire on tick).
- `trackDoneMsg` handler in Update: when `a.sleepEndOfTrackArmed()` →
  `clearSleepTimer()`, show `T("sleep_timer_done")`, flush resume position,
  return `noopMsg` (playback stays stopped; the stream has ended so the
  player is in StateStopped) instead of `cmdAdvance()`. Pause the player if
  still playing (e.g. single-track loop).
- `cancelSleepTimer` / `clearSleepTimer` reset the index to 0 as before.
