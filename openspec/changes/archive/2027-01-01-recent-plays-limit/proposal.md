# Configurable track-info recent plays limit

## Why

The track-info overlay (`i`) and CLI `--track-info` show at most 5 recent
plays hard-coded (`store.DefaultPlayHistoryRecent`). Users who listen often
to the same track may want a longer history.

## What Changes

- New persisted setting `recent_plays_limit` (default 5, valid 1..20) editable
  via the CLI (`--set-setting recent_plays_limit=N`) and read by the TUI
  track-info overlay and CLI `--track-info` / `--track-info-json` to decide
  how many `Recent plays` entries to load. Invalid or missing values fall back
  to 5.
- README, CHANGELOG, specs and tests.
