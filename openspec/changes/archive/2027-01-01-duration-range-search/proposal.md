# Duration range search `d:A..B`

## Why

`d:` matches exact durations or compares against one value (`d:>=5:00`), but
listeners often want tracks in a window ("between 3 and 6 minutes", "shorter
than 2 minutes") without remembering both operator forms; other catalogues
use a range syntax (`d:3:00..6:00`).

## What Changes

- The search tokenizer accepts a range term for the `d:` prefix:
  `d:[min]..[max]` where either side may be omitted (open-ended), using the
  same duration syntax as single values (seconds, `m:ss`, `h:mm:ss`); the
  track matches when its duration is within the inclusive range.  A bare
  `d:..` with both sides empty and malformed bounds match nothing, and
  `-d:A..B` excludes the range.  Applies everywhere the shared search
  tokenizer is used (TUI list, groups, overlays, add-to-playlist, CLI
  `--search`/`--query`).
- Help placeholder text and README search row mention the range form, with
  tests covering inclusive bounds, open-ended sides, exclusion and invalid
  ranges.
