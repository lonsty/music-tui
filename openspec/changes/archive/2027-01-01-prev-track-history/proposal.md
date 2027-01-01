# Previous-track history stack and restart-on-prev

## Why

`p` currently always steps back one row in the visible list, ignoring queued
tracks and anything played out of list order, and it jumps away from the
current track even when the listener just pressed it to restart the song.
Mature players keep a back-navigation history and treat "previous" on a track
that has played a few seconds as "restart this track".

## What Changes

- Maintain a session-scoped back-stack of played track IDs (up to 50, newest
  last), pushed whenever playback switches to a different track (manual play,
  queue advance, auto-advance, previous navigation, restore). Skipped entries
  and chip-mode temporary copies keep the same track ID.
- `p` (`playback.prev`) now: when the current track has played more than 3
  seconds, restarts it from 0 s (resuming if paused) and shows the restart
  status; otherwise plays the previous track from the back-stack (popping it,
  without pushing the current track again). When the stack is empty it falls
  back to the existing linear list behaviour, wrapping around the visible
  list.
- Going forward again after navigating back reuses the existing next-track
  logic; navigating back from a track that was itself reached from the
  back-stack does not create a loop (no re-push of the same ID consecutively).
- README feature/help text and the playback-control spec updated.
