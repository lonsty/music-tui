# Search library tracks by play count (`k:` prefix)

## Why

The app already ranks and searches by most listening dimensions: rating
(`r:`), duration (`d:`), year (`y:`), genre, format, and the library can sort
by cumulative play count (`plays`) and last played time. But search has no
equivalent for "how often did I play this": users cannot type `k:0` to find
never-played tracks, `k:>=10` to find favourites, or `k:1..3` to find
occasionally played tracks. Mature players expose a play-count search
modifier, and the shared search engine is the natural place for it.

## What Changes

- Add search field prefix `k:` (play count; `k` for "count", mnemonic to
  avoid `p:` path and `c:` comment) to the shared library search parser with
  the same numeric syntax as `r:`: exact (`k:3`), comparisons (`k:>=5`,
  `k:>0`, `k:<=2`, `k:<10`) and closed ranges (`k:1..3`, `k:..0`, `k:5..`);
  malformed or reversed ranges and non-numeric values match nothing;
  `-k:0` excludes never-played tracks. Tracks missing from the play-count
  map count as 0 plays.
- The TUI passes its loaded `playCounts` map into the library search
  matcher (Local track list, drilldown, playlist track list, add-to-playlist
  panel); the CLI passes `TrackPlayStatsMap` into `--search`, `--list-tracks`,
  `--export-*`, `--queue-*`, `--playlist-*` and every other mode that filters
  library tracks through the shared matcher (a small helper
  `store.TrackPlayCountsMap` / `library.SearchWithPlayCounts` or a
  `SearchPlayCounts` option).
- Search input placeholder/help text and README search docs list `k:`;
  spec delta in `library-browsing`; tests for parser, TUI filtering, CLI
  search and negation.
