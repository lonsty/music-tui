# Search input: Ctrl+J (Ctrl+Enter) plays from the first match

## Why

Searching in the library and pressing Enter plays only the highlighted
result. Mature players let you start playing the entire result set (e.g.
"show me all Miles Davis and play it"). Today you must clear the search and
return to the track list.

## What Changes

- In the search input scope (library, playlist list/tracks, overlays), new
  `library.search_play_all` bound to `Ctrl+J` (terminals send Ctrl+Enter as Ctrl+J) plays every track matching
  the query: in the library track list it enters sequential playback from
  the first matching track in current display order (respecting the active
  filtering); in playlist tracks it sets the visible list play context and
  plays the first visible track; in overlay searches it plays the first
  visible entry? Simpler and consistent: only bind where a track list is
  backed by the current filter — `scopeInputSearch` is shared by all
  searches. Implement for library track search and playlist tracks search:
  close the search overlay keeping the query as the active filter, move
  cursor to row 0 and play it (same as Enter after Home) — i.e. Enter plays
  the current result, Ctrl+Enter keeps the filter open? Keep the same
  semantics as Enter (which closes search and plays cursor) but first jump
  the cursor to the first result: "Play all (from first)" —
  simpler: Enter plays the selected result; Ctrl+Enter plays from the first
  matching track regardless of cursor, via `cmdPlayTrack` on the first
  visible row with the filter applied (same path as pressing Ctrl+G then
  Enter).
- README search-input table row, CHANGELOG, spec, tests.
