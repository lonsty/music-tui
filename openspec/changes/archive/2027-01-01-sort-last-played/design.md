# Design

- `internal/library/sort.go`: add `SortLastPlayed` before `SortOrderCount`;
  key `last_played`; `ParseSortOrder` case; `sortKey.lastPlayed int64`
  (UnixNano, 0 = never); new `PlaySortStats{Plays int; LastPlayedUnixNano
  int64}` passed via `SortTracksWithPlayStats`/`Desc`; existing
  `SortTracksWithPlays` keeps its signature and wraps the stats.
- `internal/store/history.go`: `TrackPlayStatsMap() map[string]PlaySortStats`
  querying `SELECT track_id, play_count, last_played_at FROM track_stats
  WHERE play_count > 0`; keep `TrackPlayCounts` as wrapper (used by stats
  completion and tests).
- TUI: rename `playCounts` map to keep both values as
  `library.PlaySortStats` map; `needsPlayCounts` returns true for plays or
  last_played; sort helper takes stats; weighted mode reads `.Plays`.
- CLI: `cachedPlayCounts` becomes `cachedPlayStats` primed for `plays` or
  `last_played`; `validSortByField` adds `last_played`; completion adds it.
