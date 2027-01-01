# Last-played sort order

## Why

The library, queue, playlist-track and CLI sort cycles already offer plays,
rating, added and genre, but there is no way to order tracks by when they were
last listened to (recently listened first), a standard sort in mature music
players. `TopPlayedTracks` already joins `track_stats.last_played_at`.

## What Changes

- New `library.SortLastPlayed` (`last_played`) appended to the sort cycle after
  `rating`: most recently played first, never-played tracks last; reversed
  puts the least recently played played tracks first and keeps never-played
  tracks last; ties fall back to artist/album ordering.
- TUI loads `last_played` alongside `play_count` in a single store query
  (`TrackPlayStatsMap`), used by local library, queue overlay, playlist-track
  and add-to-playlist sort cycles, plus weighted play-count refresh.
- CLI `--sort-by last_played` (and `--sort-desc`) supported everywhere
  `--sort-by` is, completion candidates, README/docs, tests.
