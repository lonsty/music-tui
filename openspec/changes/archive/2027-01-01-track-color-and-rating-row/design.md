# Design

## Overlay

`render_overlays.go` info overlay builds `fields` (see ~line 462) and
`statRows` (~line 424). Insert:
- After Audio row: if `rg := overlayReplayGainText(t.ReplayGainDB, t.ReplayAlbumGainDB); rg != ""` append `row(T("label_replay_gain"), rg)`.
- In statRows (after Playlists row or after Recent plays): the saved position comes from `a.infoStatsResumeMs int64` loaded alongside `a.infoStats` via `cmdLoadInfoStats` (which calls `st.TrackPlayStats`, `TrackPlaySummary`, `PlaylistsForTrack` — add `st.ResumePosition(trackID)` there). When `> 0`, append `row(T("label_resume_at"), formatDuration(time.Duration(ms)*time.Millisecond))` — check available formatting helper (`formatDuration` in render_overlays or `formatTimePair`).

## Labels

i18n keys `label_replay_gain`: "ReplayGain"/"ReplayGain" and `label_resume_at`: "Resume at"/"续播位置".

## CLI

`cli_library.go runTrackInfo`: after the Recent plays row (before Playlists)
insert conditional `Resume at: <formatTotalDuration>`? Spec says
`mm:ss`/`h:mm:ss`; use `formatDuration`-like helper in cmd: existing
`formatTotalDuration` outputs `H:MM:SS` always; pick a `formatClock` helper
`m:ss` or `h:mm:ss`. Keep spec wording: tests assert `Resume at: 0:42` for
42s and `1:02:03` for 3723s.
JSON: add field `ResumePositionMs int64 json:"resume_position_ms"` in
trackInfoJSON and fill via `st.ResumePosition(t.ID)`.
