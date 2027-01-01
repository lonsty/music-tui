# Search year and rating ranges / comparisons

## Why

Mature library managers (foobar2000, MusicBee, beets, Navidrome smart
playlists) let users filter by year and rating with comparisons and ranges,
not only exact substrings.  The duration prefix (`d:`) already supports
`>=N`, `>N`, `<=N`, `<N` and `A..B` ranges; the year prefix (`y:`) is still a
plain substring match and the rating prefix (`r:N` / `>=N` etc.) has no range
form, so queries like "1990s" (`y:1990..1999`), "newer than 2010" (`y:>=2010`)
or "2 to 3 stars" (`r:2..3`) cannot be expressed.

## What Changes

- `y:` on a pure 4-digit year or `YYYY-MM-DD` date supports comparisons
  (`y:>=1990`, `y:>1990`, `y:<=1999`, `y:<1999`) and closed ranges
  (`y:1990..1999`, open-ended `y:..1999` / `y:2000..`).  Invalid numeric year
  specs match nothing; tracks with an empty/unparseable year never satisfy a
  numeric comparison or range.  Non-numeric `y:` terms keep the existing
  substring match (e.g. `y:unknown`, partial digits `y:59` stays substring).
- `r:` supports closed ranges on the 0–5 clamped scale: `r:A..B` (and
  open-ended `r:..N`, `r:N..`), invalid or reversed ranges match nothing;
  existing `N` and `>=N`/`>N`/`<=N`/`<N` unchanged.
- Both prefixes work everywhere the shared search semantics apply (TUI lists,
  overlays, add-to-playlist panel, CLI `--query` / `--search`).
- Search placeholder/help text mention ranges where concise, README feature
  table and CHANGELOG updated, spec delta, tests in `internal/library`,
  `internal/tui`, and `cmd/music-tui`.
