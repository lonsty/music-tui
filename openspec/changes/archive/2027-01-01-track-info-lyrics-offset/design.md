# Design

- TUI: `trackStatsLoadedMsg` gets `lyricsOffsetMs int64`; `cmdLoadTrackStats`
  reads `loadLyricsOffset(a.st, trackID)` (returns duration) →
  `offset.Milliseconds()`. State `infoStatsLyricsOffsetMs`, reset on open in
  `keys.go`, set in `update.go`. `render_overlays.go` statRows adds
  `row(T("label_lyrics_offset"), formatLyricsOffsetSeconds(ms))` after the
  resume row; helper in `lyrics_offset.go`: `formatLyricsOffsetMs(ms int64)
  string` → `fmt.Sprintf("%+.1fs", float64(ms)/1000)`.
- i18n `label_lyrics_offset`: "Lyrics offset" / "歌词偏移".
- CLI: `runTrackInfo`: read setting `store.KeyLyricsOffsetPrefix+t.ID`; if
  parseable and != 0 add row `{"Lyrics offset", fmt.Sprintf("%+.1fs",
  float64(ms)/1000)}`. `trackInfoJSON` adds `LyricsOffsetMs int64
  json:"lyrics_offset_ms"`.
