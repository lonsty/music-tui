# Tasks

- [x] 1.1 `internal/store/history.go`：`PlayHistorySummary{First time.Time; Recent []time.Time}` 与 `TrackPlaySummary(trackID, limit)`；`TrackPlayHistory` 辅助
- [x] 1.2 TUI：`cmdLoadTrackStats` 携带 summary、`trackStatsLoadedMsg`/`state` 扩展、`renderInfoOverlay` 展示 `First played` 与 `Recent plays`（最多 5 行倒序）、i18n 中英文
- [x] 1.3 CLI：`--track-info` 与 `--track-info-json` 输出 `first_played_at` / `recent_plays` 及文本行
- [x] 2.1 测试：store 查询（多曲目、limit、无记录、清理后）、TUI 浮层渲染与加载（有/无历史）、CLI 文本与 JSON（空结果 `[]` 与 `null` 语义）
- [x] 2.2 README 行；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档规格（library-browsing / playback-history / cli-launcher）；CHANGELOG；`openspec validate --all --strict`
