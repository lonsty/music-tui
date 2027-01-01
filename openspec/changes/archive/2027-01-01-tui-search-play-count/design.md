# Design

- `internal/library/search.go`:
  - Add `SearchFieldPlayCount` and the `"k:"` prefix in `ParseSearchQuery`.
  - Keep the existing `Track`-only functions unchanged for callers without
    stats; add an optional play-count lookup to token matching:
    `type PlayCountFunc func(trackID string) int` and
    `TrackMatchesTokensPlayCount(t, tokens, ascii, plays)` plus
    `MatchTrackQueryPlayCount(t, raw, plays)`; `TrackMatchesQueryPrePlayCount`
    handles the new field (numeric exact / comparison / `..` range like
    `ratingMatches`, using the raw play count >= 0). Existing
    `TrackMatchesQueryPre` / `TrackMatchesTokens` call it with a nil lookup
    so `k:` matches only 0-count tracks when stats are unavailable? No:
    with a nil lookup, `k:` terms match nothing (no play data), keeping
    behaviour predictable; TUI/CLI always supply stats.
  - `SearchToken.matches` gains a `plays` parameter.
- `internal/store`: expose `TrackPlayCountsMap() (map[string]int, error)`
  reusing the existing `TrackPlayStatsMap` query.
- `internal/tui/search.go`: `selectTrackIndicesPlayCount(tracks, raw, pref,
  plays)` and `selectDrilldownIndicesPlayCount`; `applyFilter` passes
  `a.playCounts` (lazily loading once when nil and query contains a `k:`
  token? simpler: `a.playCounts` is loaded at startup and refreshed on
  play/clear; if nil, treat as empty map). Playlist filter, add panel and
  overlay filters that call `matchTrackQuery` switch to
  `matchTrackQueryPlayCount(t, raw, a.playCounts)`.
- `cmd/music-tui`: build `plays := map[string]int` once from
  `st.TrackPlayStatsMap()` in the main dispatch before modes that use search
  and pass it through the existing `query` arguments? To minimise churn,
  add a package-level `searchPlayCounts map[string]int` set in `main()` once
  (read-only after init), consulted by a new helper `matchTrackQueryCLI(t,
  raw)` used in the CLI filter functions; `TrackPlayStatsMap` is cheap
  (single query).
- i18n placeholder/help text updated with `k:`; README search row; tests.
