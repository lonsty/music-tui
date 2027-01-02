# Tasks

## 1. 实现

- [x] `internal/tui/actions_playlist.go`：新增 `playlistListQueuedMsg` 与
      `cmdQueueVisiblePlaylists`。
- [x] `internal/tui/update.go`：处理 `playlistListQueuedMsg`（错误提示 +
      `appendVisibleIDsToQueue`）。
- [x] `internal/tui/keys_playlist.go`：`handlePlaylistListAction` 增加
      `actionQueueAppendVisible` 分支收集可见歌单并返回命令。
- [x] `internal/tui/keymap.go`：`actionQueueAppendVisible` scopes 追加
      `scopePlaylistList`；`go generate ./...` 更新 README 键位表。

## 2. 测试

- [x] 新增 `internal/tui/playlist_list_append_visible_test.go`：歌单列表 `A` 按
      显示顺序展开全部可见歌单曲目入队、跳过已在队列与重复 ID、仅缺失/名称过滤
      后只入队可见歌单、无可见歌单 no-op、全部重复提示且不覆盖撤销快照、撤销恢复、
      键位解析与作用域、错误提示。
- [x] 验证：`go test ./internal/tui ./cmd/genkeys -count=1`。

## 3. 文档与门禁

- [x] `README.md` 特性行与键位表说明；`CHANGELOG.md` 添加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive playlist-list-append-visible-queue -y` →
      `openspec validate --all --strict`。
