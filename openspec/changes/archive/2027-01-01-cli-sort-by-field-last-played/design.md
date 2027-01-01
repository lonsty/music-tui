# Design

- `cmd/music-tui/cli_history.go`: `validHistorySortField` adds `added`,
  `plays`, `last_played`; `compareHistoryTracks` gains cases:
  - `added`: compare `AddedAt` unix seconds (zero last, ascending like library
    `SortRecentlyAdded`? NOTE: library sorts `added` newest first; match the
    shared CLI `--sort-by added` semantics in `library.SortTracks` — newest
    first with zero last, and `--sort-desc` keeps zero last via the existing
    `reverseIfSortDesc`? Check `sortTracksWithPlays`: for `added` the
    library's `SortTracks` orders newest first (descending by time). To stay
    consistent with `--sort-by added` on `--list-tracks`, reuse
    `library.SortTracks` semantics: compare with `sortTracksByField`?
  - Simpler: `compareHistoryTracks` for `added` returns newer-first (same as
    `library` order): `ta.After(tb)` -> -1, zero last. `--sort-desc` then
    reverses so oldest-first but zero still last (mirror `reverseRatedEntries`
    with a zero-last helper, like `sortYearCmp` for missing years).
  - `plays`/`last_played`: compare from `cachedPlayCounts` (prime in `main`
    via `primePlayCounts` when sortByField == plays/last_played) — highest
    plays first and most recent last_played first, unplayed last; desc
    reverses played block keeping unplayed last.
- `cmd/music-tui/sort_direction.go`: `primePlayCounts` condition already
  matches `sortByField` "plays"/"last_played" — it only runs when
  `sortByField` is set; `main` sets `sortByField = cli.sortBy` only. Set
  `sortByField` from `cli.historySortField` too when it is plays/last_played.
- completions: add the three fields to `completionValueFlags["sort-by-field"]`
  sorted list and `main_test.go` expected strings.
- tests: CLI history/top-played sorting by added/plays/last_played text & JSON,
  `--sort-desc`, invalid still rejected, completion candidate test.
