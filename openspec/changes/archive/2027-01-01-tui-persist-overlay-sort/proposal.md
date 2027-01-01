# Persist recent, top-played and duplicates overlay sort preferences

## Why

Round 672 persisted the playlist track, queue and playlist-list sort fields
and directions across restarts. The remaining sortable surfaces — the recent
(`5`), top-played (`6`) and duplicate-report (`7`) overlays — still reset to
their defaults on every close and reopen, so a user who prefers "recent by
title" or "duplicates by count" has to press `o` repeatedly after each
restart. Mature players remember per-view sort preferences. This change
brings these three overlays under the same `o`/`O` persistence scheme.

## What Changes

- Add persisted settings `recent_sort` / `recent_sort_desc`, `top_played_sort`
  / `top_played_sort_desc` and `duplicates_sort` / `duplicates_sort_desc`.
  Values are the existing order identifiers (`recent` / `count` defaults;
  `title`, `artist`, `album`, `format`, `year`, `duration`, `genre`, `rating`
  for recent/top-played; `identity`, `count`, `quality` for duplicates) and
  `1`/`0` for direction; invalid values fall back to the defaults.
- `o` and `O` in those overlays save the new field and direction. The
  restored field/direction becomes the starting point for the next `o`/`O`
  and is applied whenever the overlay is (re)opened or its data reloads
  (`recentLoadedMsg`, `topPlayedLoadedMsg`, opening duplicates), keeping the
  cursor on the same track/group.
- Closing an overlay no longer resets its sort; the sort is transient only
  in the sense that it is a view preference, never rewriting stored history,
  stats or duplicate groups.
- `u` undo within the window still restores the pre-sort display order and
  resets the sort to its default (unchanged behaviour), and now persists the
  reset defaults too.
- Docs/spec: playback-history spec describes the persistence and default
  fallback; README feature row and CHANGELOG updated; tests for round-trip,
  restore on open, invalid values, and undo resetting persisted defaults.
