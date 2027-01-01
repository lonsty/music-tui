# Session summary: skipped count and theme/icon set

## Why

`--session` / `--session-json` report the saved playback session but omit
fields the session persists: how many queued tracks are flagged skipped, the
persisted theme and icon set. Scripts/status bars can't inspect those without
reading raw settings.

## What Changes

- `--session` prints `Queue skipped: N` after `Queue: N tracks` and
  `Theme: <name>` and `Icon set: <name>` after `Local view:`.
- `--session-json` adds `queue_skipped` (int), `theme` and `icon_set`
  (strings, defaults mocha / nerd? use setting value or defaults `mocha` and
  `unicode`? check iconSet defaults), plus `sort_order` (raw setting or
  default `artist_album`)? Keep to queue_skipped, theme, icon_set.
- Existing output lines order preserved; tests updated; README/CHANGELOG.
