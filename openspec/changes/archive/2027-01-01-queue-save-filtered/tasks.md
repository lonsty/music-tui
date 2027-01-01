# Tasks

- [x] 1.1 `internal/tui/queue.go`：`actionQueueSavePlaylist` 空判定改为 `queueViewLen()`；`cmdSaveQueuePlaylist` 收集当前可见条目 ID
- [x] 2.1 测试：未过滤保存完整队列（跳过缺失）、过滤后只保存可见条目、过滤无结果不创建歌单
- [x] 2.2 README 说明；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档 `playback-queue` 规格；CHANGELOG；`openspec validate --all --strict`
