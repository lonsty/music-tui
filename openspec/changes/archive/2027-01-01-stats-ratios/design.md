# Design

- `store.CountResumePositions()` already exists; for stats count only rows
  whose track still exists: `len(entries)` from `ListResumePositions()`
  (which joins tracks).
- Completion: build a `playCounts` map via `st.TrackPlayCounts()`; sum
  `tr.Duration` for tracks with count > 0 into listened; percent =
  listened/total*100 rounded to 1 decimal (2 decimal arithmetic: use
  `math.Round(pct*10)/10`), 0 when total == 0. Tracks longer than zero only.
- JSON fields appended to `statsJSONResult` (existing fields unchanged).
- Session info: add `resume_positions` int in the session JSON struct and
  the text line after existing lines (check `runSessionInfo` output order).
