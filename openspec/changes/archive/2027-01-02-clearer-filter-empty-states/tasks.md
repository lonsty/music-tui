# Tasks

## 1. 规格

- [x] `specs/library-browsing/spec.md`：ADDED「过滤空态说明与清除提示」。
- [x] `specs/playlist-management/spec.md`：MODIFIED 歌单曲目空态相关需求（保留
      原 Scenario 名称；如现有需求已覆盖则只补 Scenario）。

## 2. 实现

- [x] `internal/tui/i18n.go`：新增 EN/ZH 文案键。
- [x] `internal/tui/render_tracklist_shared.go`：过滤导致空列表时显示筛选说明与
      清除提示 chip。
- [x] `internal/tui/render_tab_groups.go`：分组视图过滤空态说明与清除提示。

## 3. 测试

- [x] `internal/tui/filter_empty_state_test.go`：本地曲目列表、下钻列表、歌单
      曲目列表、分组视图在仅收藏 / 最近添加 / 名称过滤下无结果的空态与清除
      提示；空库无过滤保持原空态。
- [x] `go test ./internal/tui -count=1`。

## 4. 文档与门禁

- [x] `README.md` 功能表补充过滤空态说明；`CHANGELOG.md` `[Unreleased]` 追加
      条目（`TestChangelogStructure` 结构不变）。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive clearer-filter-empty-states -y` →
      `openspec validate --all --strict`。
