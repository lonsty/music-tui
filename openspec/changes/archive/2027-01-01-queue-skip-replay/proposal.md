# Queue skip-recent action and replay-current action

## Why

Listeners who want to move past a track they do not want to hear right now
have to open the queue, remove it, or skip manually until it will not come
back. There is no way to hide a track from the current queue for the
remainder of the session, and no single key to restart the current track
from the beginning while in the track list.

## What Changes

- Add a "skip" flag to persisted queue entries (stored alongside `queue_ids`
  as the `queue_skipped` JSON array, saved on exit and restored at startup):
  pressing `h` in the queue overlay marks the selected entry skipped, which
  removes it from the upcoming playback sequence without deleting it from the
  queue list (shown dimmed with a `⊘` marker), and `H` clears the flag.
  Skipped entries are skipped by automatic advancement and by shuffle draws
  but remain visible in the queue overlay and `--queue` output.
- Add `playback.restart` bound to `z` in the normal track list view and
  fullscreen player: seeks the currently playing track to the beginning and
  resumes playback.
- Expose the skip state in `--queue-json` output as `"skipped": true|false`;
  clearing the queue clears skipped flags and the flag is dropped when an
  entry leaves the queue.
