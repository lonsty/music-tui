# Tasks

## 1. 共享助手

- [x] `internal/tui/queue.go`：新增 `appendVisibleIDsToQueue` /
      `appendVisibleTracksToQueue`，`appendVisibleToQueue` 委托给前者。

## 2. 浮层接线与键位

- [x] `recent.go`、`top_played.go`、`duplicates.go`、`listening_stats.go`
      的 action switch 增加 `actionQueueAppendVisible` 分支。
- [x] `keymap.go` 扩展 `actionQueueAppendVisible` 的 scopes；`go generate ./...`
      重新生成 README 键位表。

## 3. 测试

- [x] 新增 `internal/tui/queue_append_visible_overlays_test.go`：各浮层 `A` 整批
      入队顺序、跳过已在队列与重复、空列表 no-op、全部重复提示且不覆盖撤销快照、
      过滤/窗口后的可见集合、重复曲目最佳成员、撤销恢复、键位解析与作用域
      （搜索输入态与队列浮层不被拦截）。
- [x] 验证：`go test ./internal/tui ./cmd/genkeys -count=1`。

## 4. 文档与门禁

- [x] `README.md` 特性行与键位表说明；`CHANGELOG.md` 添加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive queue-append-visible-overlays -y` →
      `openspec validate --all --strict`。
