# Design

- `internal/store/settings_keys.go`: add `KeyRecentPlaysLimit =
  "recent_plays_limit"`; helper `RecentPlaysLimit()` in `internal/store`:
  reads the setting, parses int, clamps to [MinRecentPlaysLimit=1,
  MaxRecentPlaysLimit=20], default DefaultRecentPlaysLimit (5).
- `cmd/music-tui/cli_library.go`: `--track-info` and `--track-info-json` call
  `st.RecentPlaysLimit()` and pass it to `st.TrackPlaySummary(t.ID, limit)`.
- `internal/tui`: `cmdLoadTrackStats` loads the limit (via `a.st`) and passes
  it to `TrackPlaySummary`; falls back to the default when unavailable.
