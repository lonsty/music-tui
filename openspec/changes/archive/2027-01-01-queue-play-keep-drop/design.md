# Design

- New ActionIDs `actionQueuePlayKeep = "queue.play_keep"` (key `l`, scope
  overlay.queue, group object) and `actionQueueDropPlayed = "queue.drop_played"`
  (key `r`, scope overlay.queue).
- `playKeepSelectedQueueItem()`: resolve displayed row → ids[idx], find track
  by ID; missing → notice; else closeOverlay without touching ids/skipped/
  undoClear and return `cmdPlayTrackByID(id)` (use non-auto explicit play).
  Wait: cmdPlayTrackByID uses cmdPlayTrackValue which flushes resume and uses
  history push via playResultMsg — good. The queue is NOT consumed, so the
  played entry stays and normal auto-advance later pops from head as usual.
- `dropQueueUpToPlaying()`: if currentTrack nil or not in ids → status
  `queue_not_in_list`… use `track_not_in_list` existing key and return. Find
  real index of currentTrack.ID in a.ids; snapshot with kind
  undoQueueRemoveOp? Use a new kind `undoQueueDropPlayedOp` that checks
  expected ids; snapshot ids before, cursor clamped. Remove ids[:idx+1] and
  prune skipped flags; persist; status `queue_dropped_played` (fmt %d).
  Refresh filter, clamp cursor, keep visible.
