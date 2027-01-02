# Tasks

## 1. 规格

- [x] `specs/library-browsing/spec.md`：MODIFIED「过滤空态说明与清除提示」，保留
      原 Scenario 名称，新增空库重载 chip Scenario。
- [x] `specs/playlist-management/spec.md`：MODIFIED「歌单曲目搜索」，保留原
      Scenario 名称，补充空歌单重载 chip Scenario。

## 2. 实现

- [x] `internal/tui/context_local.go`：空态动作提示加入 `actionReload`。
- [x] `internal/tui/render_tab_groups.go`：空库分组视图显示注册表 chip 行。
- [x] `internal/tui/render_tracklist_shared.go`：空态 helper 复用注册表 chip 行
      （已由 EmptyHints 驱动，确认歌单空态包含 Ctrl+R）。

## 3. 测试

- [x] `internal/tui/empty_state_reload_hint_test.go`：覆盖本地、分组、歌单空态
      与过滤空态。
- [x] `go test ./internal/tui -count=1`。

## 4. 文档与门禁

- [x] `README.md` 快速上手补充空库 `Ctrl+R`；`CHANGELOG.md` `[Unreleased]`
      追加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive empty-library-reload-hints -y` →
      `openspec validate --all --strict`。
