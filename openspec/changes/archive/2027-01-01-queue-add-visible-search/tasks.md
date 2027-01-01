# Tasks

- [x] 1.1 keymap 新增 `queue.append_visible` 绑定 `A`（`scopeLocalTracks`、`scopePlaylistTracks`）；i18n 中英文键 `hint_queue_visible` / `action_queue_append_visible` / `queue_added_many`
- [x] 1.2 `handleSharedTrackListAction` 实现 `appendVisibleToQueue(ctx)`：遍历可见列表去重入队、单次快照、零新增提示重复
- [x] 2.1 测试：本地库搜索过滤后整批入队、挂起下钻、仅收藏筛选、歌单曲目层过滤、重复条目跳过、空列表 no-op、撤销恢复、键位解析与 README 生成块
- [x] 2.2 README 功能行、`go generate ./...`、golden 更新；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档规格（library-browsing / keybinding-system / playback-queue），CHANGELOG，`openspec validate --all --strict`
