# Design

## Storage

- Migration v13 creates `track_resume(track_id TEXT PRIMARY KEY REFERENCES
  tracks(id) ON DELETE CASCADE, position_ms INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL DEFAULT 0)`.
- Store API: `SaveResumePosition(trackID string, positionMs int64)`,
  `ResumePosition(trackID string) (int64, bool)`,
  `ClearResumePosition(trackID string)`,
  `ClearAllResumePositions() (int, error)`,
  `ListResumePositions() ([]ResumePositionEntry, error)` where the entry
  carries TrackID, Path, Title, Artist, PositionMs, DurationMs, UpdatedAt
  (only tracks still in the library). Deleting a track (`DeleteTrack` /
  `PruneMissing` / sync delete) cascades the row.

## Setting

- `store.KeyResumeMemory = "resume_memory"` with `ValOn` / `ValOff`; default
  on when the key is absent. TUI global `resumeMemoryOn atomic.Bool`
  restored in `applyGlobalPrefsMap` (same pattern as theme / ReplayGain),
  saved in `saveSession`, settings field `settingsFieldResumeMemory` after
  ReplayGain cycling On / Off with status `Resume memory: On`.
- `ActiveResumeMemory() bool` / `setResumeMemory(bool)` exported in
  `internal/tui/resume_position.go`.

## Playback integration

- `resumePositionFor(track) time.Duration`: queries the store when a store
  is attached; returns 0 if disabled, missing, < resumeMinPos (5s), or the
  stored value is within 3s of the end (purges the row). Only local library
  tracks are remembered (no chip-mode cached copies, which use the same
  track ID but are not in the library — lookup by `track.ID` and verify the
  path matches).
- `actions_playback.go`: `cmdPlayTrackValueAuto` and `cmdRestoreSession`
  choose `PlaySourceAt(src, pos)` when pos > 0, else `PlaySource`.
- TUI tick (every 500ms while playing) calls `flushResumePosition(false)`
  which writes the current position at most once per 5s when the track is
  within the track; explicit flush on pause/stop/quit/track-change writes
  unconditionally and clears when position ≥ duration−3s (or ≥97%).
- Starting a new track flushes the previous track's position first (in
  `cmdPlayTrackValueAuto` before switching, from the current track); the
  save runs synchronously in the existing tea.Cmd goroutine.

## CLI

- `--list-resume-positions[-json]`, `--clear-resume-positions` wired like
  the existing lyrics-offset options; README CLI table + completion tests.
