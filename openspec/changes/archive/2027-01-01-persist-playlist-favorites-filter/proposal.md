# Persist the playlist favourites-only filter

## Why

The Local library already persists its `F` favourites-only filter in the
`favorites_only` setting and restores it on restart. The playlist track level
has the same `F` toggle, but its state lives only in memory and is reset every
time a playlist is opened or the app restarts. Users who listen to a playlist
restricted to favourites expect that preference to survive like the Local one.

## What Changes

- Persist the playlist track-level favourites-only filter in a dedicated
  `playlist_favorites_only` setting (`1` on / `0` off, missing or unknown
  means off) so it stays independent of the Local `favorites_only` setting.
- Restore the setting at startup; every toggle (on/off) and clear (Esc or
  filter cascade) writes it back; opening a playlist from the playlist list
  keeps the persisted state instead of resetting it to off.
- Removing a playlist, loading a missing playlist or returning to the
  playlist list still leaves the filter untouched on disk; a fresh playlist
  opened from the list shows only its favourites when the setting is on.
- Spec deltas in `library-browsing` (MODIFIED 播放列表收藏筛选 or the existing
  playlist favourites requirement) and `settings-session` (settings key list
  in persistence), README feature row, CHANGELOG and tests covering restore,
  toggle persistence, Esc clear persistence and independence from the Local
  filter.
