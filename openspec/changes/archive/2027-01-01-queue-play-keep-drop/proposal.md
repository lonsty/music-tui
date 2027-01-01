# Queue: play a selection without consuming it, and drop entries up to the playing track

## Why

`Enter` in the queue overlay removes the selected entry and every entry
before it, which is wrong when the queue is a curated watch-list and the user
wants to audition one item. Conversely, after listening through the head of
the queue there is no one-key way to clear everything up to (and including)
the currently playing track.

## What Changes

- Queue overlay `l` (`queue.play_keep`): plays the selected entry and closes
  the overlay without removing anything from the queue (missing track follows
  the existing missing-track notice). The queue keeps its order and undo
  state untouched.
- Queue overlay `r` (`queue.drop_played`): removes every queue entry up to
  and including the currently playing track, recording the standard
  undoable queue snapshot (`u` restores within 5 s); shows a status notice
  and does nothing when nothing is playing or the playing track is not
  queued.
- README queue row, generated key tables, specs and tests updated.
