# Sleep timer end-of-track mode and persisted presets

## Why

The sleep timer only offers fixed minute presets (15/30/60) and always pauses
mid-song when it fires, cutting lyrics and fading audio abruptly. Listeners
commonly want a timer that finishes the current track before stopping, and a
longer preset (90 minutes) for full albums or films.

## What Changes

- Sleep timer presets become Off → 15m → 30m → 60m → 90m → End of track →
  Off.  The new "End of track" preset does not arm a deadline: playback stops
  (pauses) when the current track finishes, the next track is not started,
  and the status bar chip shows `Sleep: End of track` until it fires or is
  cancelled with `T`.
- When "End of track" is selected the next automatic track completion
  (`trackDoneMsg`) clears the timer and pauses/stops instead of advancing;
  manual next/prev still works and keeps the timer armed (the new track's
  end will stop playback) — cancel with `T` to keep playing.
- Switching to another preset replaces "End of track"; cycling past 90m
  enters "End of track" and then Off.
- README feature/help text, specs and tests updated.
