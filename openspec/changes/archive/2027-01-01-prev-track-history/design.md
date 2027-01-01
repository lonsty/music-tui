# Design

## State

`PlaybackState` gains `playHistory []string` (track IDs, oldest first, newest
last, capped at `playHistoryLimit = 50`).

- `pushPlayHistory(id string)`: ignores empty IDs, no-op when the newest entry
  already equals id, trims to the cap.
- Push happens in `Update` on `playResultMsg` (the single place where
  `currentTrack` changes): if the previous `currentTrack` was non-nil and its
  ID differs from `msg.track.ID`, push the previous ID. Restart/prev-restart
  keep the same ID so nothing is pushed.
- `popPlayHistory()` returns and removes the newest ID that still exists in
  the library (drops IDs no longer present); returns `""` when empty.

## Previous action

`cmdPlayPrev()` becomes:
1. If `a.currentTrack != nil` and the player is attached with
   `Position() >= prevRestartThreshold (3s)`: show the restart status
   (`T("restart_status")`), clear the saved resume position for the track,
   and return `cmdSeekAndResume(0)`.
2. Otherwise pop the back-stack; if an ID is found, play it by ID
   (`cmdPlayTrackByID`).
3. Otherwise fall back to the existing linear previous-row behaviour in the
   filtered list.

The `play` and `p` actions remain bound to the same keys; only the behaviour
changes. Automatic advancement (`cmdAdvance`) still pushes history through the
same `playResultMsg` path.
