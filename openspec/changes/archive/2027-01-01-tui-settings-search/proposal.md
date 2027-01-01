# Search within the settings overlay

## Why

The settings overlay has grown to seventeen fields (music directory, p2chip
options, language, format, icons, theme, panels, sort, online lyrics,
ReplayGain, resume, EQ, seek/volume step, recent plays, playback speed).
Getting to a field means pressing `j`/`k` through a long list. The help
overlay and every list already support `/` search with the shared search
tokens; the settings overlay should offer the same lookup, matching field
labels (localized) and current value text.

## What Changes

- Add action `settings.search` bound to `/` in the settings browse scope.
  Pressing `/` opens a shared search input row as the overlay title (same
  pattern as help search): typing filters the settings rows to fields whose
  label or rendered current value matches every token of the query with the
  shared tokenizer (AND terms, quoted phrases, `-` exclusion, case
  insensitive). Section headers stay only when at least one field from that
  section matches; blank/helper rows are hidden while filtering.
- `Enter` closes the input and keeps the filter, showing a query chip in the
  title; `Esc` cancels (clears filter) while `j`/`k` and `Enter` keep working
  on the filtered field list (Enter activates the highlighted field); re-
  pressing `/` edits the current query; closing the overlay clears the query.
- The filter lives in a new `settingsQuery` field on OverlayState and never
  touches persisted settings or values; unfiltered layout is unchanged.
- i18n zh/en strings, keybinding-system and settings-session spec deltas,
  README key table via `go generate` (help golden snapshots regenerated), tests.
