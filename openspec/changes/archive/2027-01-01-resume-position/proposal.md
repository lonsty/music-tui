# Per-track resume positions

## Why

Pausing a long mix, podcast-style track or live recording and coming back
later always restarts it from 0 s: only the last session's single track has a
saved position. Listeners expect the player to remember where each track was
left, skip back over the intro when revisiting, and forget positions near the
end.

## What Changes

- New setting `resume_memory` (`on` by default / `off`) exposed as a
  `Resume memory` field in the settings overlay (after ReplayGain), persisted
  immediately, restored at startup and saved on exit.
- While playing, the current track's position is stored periodically in the
  new `track_resume` table (migration v13: `track_id TEXT PRIMARY KEY`,
  `position_ms INTEGER NOT NULL`). On Play/Pause/Stop/Quit and on track
  change the position is flushed; a track saved within the last 3 seconds of
  its end (or past 97%) clears its position instead so finished tracks start
  fresh.
- Starting a track (manual play, auto-advance, queue advance, restore)
  resumes from its saved position when resume memory is on and the position
  is between 5s and duration−5s, skipping ahead via `PlaySourceAt`; with the
  setting off tracks always start at 0 and saved positions are ignored.
- `--clear-resume-positions` deletes every saved position and prints
  `Cleared N resume positions`; `--list-resume-positions` / `--list-resume-positions-json`
  list them (`path<TAB>position<TAB>duration` / JSON array with `track_id`,
  `path`, `position_ms`, `duration_ms`, `percent`), sorted by path.
