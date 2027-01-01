# Persist the playlist-list missing-only filter

## Why

The playlist list's `M` (`playlist.list_filter_missing`) missing-only filter
is the last filter that resets on every launch. The Local library
favourites-only filter, the playlist favourites-only filter and the
recently-added window are all persisted, so a user who works through
playlists with broken paths wants the "Only playlists with missing tracks"
view to survive restarts too.

## What Changes

- Persist the playlist-list missing-only filter to a dedicated
  `playlist_list_missing_only` setting (`1` on / `0` off, missing or invalid
  values fall back to off) so it stays independent of the Local
  `favorites_only` and playlist `playlist_favorites_only` settings.
- Restore it at startup; every `M` toggle, `X` cleanup / Esc clear of the
  missing filter and the shared `clearPlaylistListSearch` path writes it
  back; reloading playlists or refreshing the list keeps the filter active.
- Spec delta in `playlist-management` (MODIFIED 仅显示含缺失曲目的歌单,
  replacing the non-persistence sentence and adding a restore scenario),
  README feature row, CHANGELOG and tests covering toggle persistence,
  restore at startup, invalid value fallback, Esc clear and independence
  from the other filter settings.
