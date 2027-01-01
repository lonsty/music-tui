# Extend --sort-by-field with shared library sort fields

## Why

`--history` / `--top-played` (and their JSON forms) accept `--sort-by-field`
with only title, artist, album, format, year, duration, genre and rating.
The TUI's recent and top-played overlays already sort by the same fields and
the library supports added (`added`), play count (`plays`) and last played
(`last_played`), and CLI `--sort-by` already accepts those shared fields for
other lists. Users scripting history reports cannot sort by when a track was
added or how many times it was played, even though the data is right there.

## What Changes

- Extend `--sort-by-field` to accept `added` (library added time, newest
  first like the library sort: zero added times last), `plays` (cumulative
  play count, highest first, top-played default order) and `last_played`
  (most recent play first). `--sort-desc` reverses them with the shared
  "missing/zero stays last" semantics for `added`, and plain reversal otherwise.
  For `plays`/`last_played` the CLI uses the same play-statistics snapshot
  loaded for `--sort-by` (`primePlayCounts` now also primes when the field is
  one of them).
- `--sort-by-field` help text, error message, completion candidates and
  `cmd/music-tui/main_test.go` expected completion strings list the new
  fields; README command-line table mentions them; cli-launcher spec updated.
- Does not change default output when the option is absent.
