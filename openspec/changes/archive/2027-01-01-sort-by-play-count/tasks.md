# Tasks

- [x] 1.1 `internal/library/sort.go`：新增 `SortPlayCount`、键 `plays`、`SortTracksWithPlays*` 与比较逻辑
- [x] 1.2 `internal/store/history.go`：新增 `TrackPlayCounts() (map[string]int, error)`
- [x] 2.1 `internal/tui`：`sortLocalTracks`、`sortOrderLabel`、i18n `sort_plays`、启动/同步/切排序时加载计数并重排
- [x] 2.2 `cmd/music-tui`：`validSortByField` 加 `plays`、`sortTracksByField` 及各 `SortTracks` 调用点使用注入计数、帮助文本
- [x] 3.1 测试：library 排序（含倒序与缺失）、store TrackPlayCounts、TUI 切到播放次数排序与加载、CLI `--sort-by plays`（文本/JSON）
- [x] 3.2 文档：README 排序说明与生成块；归档规格；CHANGELOG；全量门禁与 `openspec validate --all --strict`
