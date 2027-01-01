# Tasks

- [x] 1.1 `internal/tui/sort_order.go`：新增 `sortLocalTracksWith` 并由 `sortLocalTracks` 复用
- [x] 1.2 `internal/tui/queue.go`（队列 `o`/`O`）与 `internal/tui/context_playlist.go`（歌单曲目 `o`/`O`）使用共享辅助注入 `a.playCounts`；切到 `plays` 时返回 `cmdLoadPlayCounts()`
- [x] 1.3 `internal/tui/top_played.go`：清除/移除/恢复统计命令返回 `playCountsDirtyMsg{}`，`Update` 刷新缓存并按需重排
- [x] 2.1 测试：队列/歌单 `plays` 正倒序、未播放末尾、加载命令、统计清除后缓存失效与本地曲库重排
- [x] 2.2 README 说明；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档规格（playback-queue / playlist-management）；CHANGELOG；`openspec validate --all --strict`
