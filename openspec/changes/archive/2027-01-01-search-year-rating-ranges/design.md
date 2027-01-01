# Design

- `internal/library/search.go`:
  - `yearMatches(rawYear, q string) bool`: if `q` carries an operator
    (`cutDurationOp` style helper `cutCompareOp`) or `..`, parse side(s) with
    `parseYearSpec` (4-digit integer, or `YYYY-MM-DD` taking the first 4
    digits; reject non-numeric).  `parseYearSpec` invalid → false.  `have :=
    parseTrackYear(rawYear)` (normaliseYear; 0 = unknown → false for numeric
    forms).  Otherwise fall back to `ContainsFold(rawYear, q)`.
  - `ratingMatches`: after existing operator handling, if `q` contains `..`
    parse `lo..hi` with open sides; both empty, non-numeric, out of range 0–5,
    or lo > hi → false; compare against clamped `NormalizeRating(rating)`.
- `SearchFieldYear` case calls `yearMatches(t.Year, q)` (q is lower-cased).
- Tests: table-driven in new `internal/library/search_year_rating_range_test.go`
  plus tokenizer integration; TUI filter test verifying query reaches
  `selectTrackIndices`; CLI `--search` query test.
