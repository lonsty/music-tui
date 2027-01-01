# Design

## Queue skipped flags

The queue is persisted as a JSON string array under the `queue_ids` setting
(`encodeQueueIDs` / `parseQueueIDs`). Rather than a new table, skipped state
is stored as a parallel JSON array of track IDs under the new
`queue_skipped` setting (`store.KeyQueueSkipped`) holding the IDs currently
flagged skipped.

- TUI `QueueState` gains `skipped map[string]bool` (nil/empty = none skipped).
- `saveSession` writes `queue_skipped` via `encodeQueueSkipped`; session
  loading reads it in `loadSession` (`SessionState.QueueSkipped []string`)
  and `restoreQueue` restores flags for IDs still in the queue.
- `h` (`queue.skip` action, scope overlay.queue) sets the flag on the row
  under the cursor and shows a status message; `H` (`queue.unskip`) clears it.
  Both persist immediately when a store is attached, and are undoable through
  the existing queue undo snapshot (snapshot also captures the skipped map).
- Rows flagged skipped render dimmed with a `⊘ ` marker in the number column
  area (and the total duration excludes skipped entries so the title total
  reflects what will play).
- `popPlayableQueueID` consumes the first non-skipped playable entry; when
  every remaining entry is skipped it falls back to consuming skipped entries
  in order so playback never dead-ends. `cmdAdvance` / `cmdAdvanceAfterFailure`
  use it; `el` (random / weighted) draws exclude skipped tracks (falling back
  to including them when all visible tracks are skipped).
- Clearing the queue, removing an entry, pruning, dedupe etc. drop flags for
  removed IDs; re-enqueuing an ID (`enqueue`) clears its skipped flag.
- CLI `--queue-json` adds `Skipped bool \`json:"skipped"\`` to
  `queueJSONTrack` from the `queue_skipped` setting; missing entries keep
  `{"id":..., "missing":true}` unchanged.

## Restart action

- New `playback.restart` action bound to `z` in `scopeLocalTracks`,
  `scopePlaylistTracks`, `scopeFullscreen` (and tracklist variants as used by
  the track list scopes). Handler seeks to position 0 and resumes if paused
  (`cmdSeekAndResume(0)`), showing the localised `Replay track` status message
  for 2 seconds; no-op without a current track.
