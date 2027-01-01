# Design

`internal/library/search.go` `durationMatches(d, q)`:
- After stripping operator prefix, if `q` contains `".."` and has no
  comparison operator prefix, split into lo, hi (only one `..` allowed; more
  → false).  Parse each non-empty side with the existing single-value parser
  extracted as `parseDurationSpec(s) (time.Duration, bool)`.  Empty sides
  mean unbounded.  Both empty → false.  Check `lo <= have <= hi` (inclusive,
  have clamped to >= 0; unknown duration 0 compares as 0 as today).
- Operator forms keep their current behaviour; if an operator is present a
  `..` inside the value is simply invalid (already false via digit check).
- Update the English/Chinese `search_placeholder` i18n strings to include
  `d: m:ss..m:ss` hint; README search feature row.
