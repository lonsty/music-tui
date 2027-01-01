# Persist playlist-track, queue and playlist-list sort preferences across restarts

## Why

The Local library sort field and direction are persisted (`sort_order` /
`sort_desc`), but the three sibling sort cycles reset every launch: the
playlist track-level sort (`playlist.sort` / `playlist.sort_desc`) stays in
memory only, and the queue overlay sort (`queue.sort` / `queue.sort_desc`)
and playlist-list sort (`playlist.list_sort` / `playlist.list_sort_desc`)
are lost on quit. Users who prefer a fixed order keep re-cycling after every
restart.

## What Changes

- Persist the playlist track-level sort field and direction
  (`playlist_sort_order` / `playlist_sort_desc`), the queue overlay sort
  field and direction (`queue_sort_order` / `queue_sort_desc`) and the
  playlist-list sort field and direction (`playlist_list_sort` /
  `playlist_list_sort_desc`) whenever the user changes them, and restore
  them on startup.
- Playlist track-level sort is stored as the *field preference*; the actual
  track order still only changes when `playlist.sort` persists the reorder
  to the playlist. Restored preferences drive the next `o` cycle position
  and the next `O` toggle direction. Same for the queue overlay and the
  playlist list (both of which reorder only on explicit user action and
  keep a 5-second undo snapshot).
- Invalid, missing or unknown stored values fall back to the existing
  defaults (artist/album ascending for playlists and queue; no field for the
  playlist list).
- Spec deltas for `settings-session`, `playlist-management`,
  `playback-queue`; README settings section note and CHANGELOG; tests for
  save, restore, fallback and toggle direction.
