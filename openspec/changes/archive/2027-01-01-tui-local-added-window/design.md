# Design

- State: `LibraryState.addedWindowDays int` (0 = all time). Reset only on
  restart; never persisted (session-only like the overlay windows).
- Filtering: extend `applyFilter` so the candidate positions are restricted
  to tracks whose `AddedAt` is inside the window when `addedWindowDays > 0`,
  using a helper `trackAddedWithin(t, now, days)` that mirrors
  `store.FilterPlayLogDays` (UTC day buckets: today counts as day 1, window
  starts at UTC midnight `days-1` ago; a zero `AddedAt` is excluded).
  Candidate restriction happens before search matching so
  `selectTrackIndicesWithStats` stays unchanged; add a variant
  `selectTrackIndicesWindowed` or pre-filter via a predicate
  `trackPassesAddedWindow`. Drilldown uses the same predicate.
- Groups: `rebuildGroups` filters `preferred` with the window when active;
  `groupsPref`/new `groupsAddedWindow` invalidation triggers a rebuild when
  the window changes (in addition to `groupsFavOnly`).
- Key binding: new ActionID `library.cycle_added_window = "library.cycle_added_window"`,
  key `N`, scopes `scopeLocalTracks`, `scopeLocalGroups`, `scopeGroup`,
  group `groupView` (same as `library.view_*`/`l`), rank between sort keys;
  generated README key tables update via `go generate`.
- i18n: labels `action_cycle_added_window`, `added_window_status` (with the
  localized window name: All / 1 day / 7 days / 30 days / 90 days / 365 days —
  reuse `windowChip` labels where possible), `added_window_chip` used by
  `addedWindowChip()` in the tracklist header and group list header.
- Clear: in `clearSearchFilter` and the Esc cascade condition include
  `addedWindowDays > 0` for the Local tab so `Esc` clears the window too; when
  no other filter is active `Esc` still clears just the window.
- Empty states: keep the existing empty message; when only the window filters
  everything out the list is simply empty (header chip explains why), matching
  the search empty-state style without new strings.
