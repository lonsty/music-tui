# Tasks

## 1. 实现

- [x] `internal/tui/groups.go` 的 `handleGroupAction` 增加 `actionQueueAppendVisible`
      分支，收集可见分组的组内有效曲目 ID 后调用 `appendVisibleIDsToQueue`。
- [x] `internal/tui/keymap.go` 的 `actionQueueAppendVisible` scopes 追加
      `scopeGroup`；`go generate ./...` 更新 README 键位表。

## 2. 测试

- [x] 新增 `internal/tui/group_append_visible_test.go`：专辑 / 艺术家 / 曲风视图
      `A` 按分组显示顺序展开追加、跳过已在队列与空/重复 ID、全部重复提示且不覆盖
      撤销快照、搜索/时间窗口/仅收藏过滤后只入队可见分组、无可见分组 no-op、
      撤销恢复、键位解析（`scopeGroup` 解析 A、下钻曲目列表仍解析 A）。
- [x] 验证：`go test ./internal/tui ./cmd/genkeys -count=1`。

## 3. 文档与门禁

- [x] `README.md` 特性行与键位表说明；`CHANGELOG.md` 添加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive group-append-visible-queue -y` →
      `openspec validate --all --strict`。
