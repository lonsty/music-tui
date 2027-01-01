# Tasks

- [x] 1.1 抽取共享 `sortPlaylistSlice`（CLI）并让 TUI 复用；`App.plListSortDesc` 状态
- [x] 1.2 keymap 新增 `playlist.list_sort_desc` 绑定 `O`（`scopePlaylistList`）与 i18n 文案；`handlePlaylistListAction` 路由；`sortPlaylistList` 支持方向
- [x] 2.1 测试：TUI `O` 切换方向（名称/曲目数倒序、默认字段先按名称倒序、撤销快照、持久化顺序、光标保持、状态提示）；keymap 解析测试；CLI 行为不变回归
- [x] 2.2 README 功能行、`go generate ./...`、golden 更新；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档规格（playlist-management / keybinding-system），CHANGELOG，`openspec validate --all --strict`
