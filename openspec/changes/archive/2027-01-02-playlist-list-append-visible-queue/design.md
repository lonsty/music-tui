# Design

## 现状

- 歌单列表层级（`handlePlaylistListAction`）的 `I` / `H` 通过 `cmdQueuePlaylist`
  异步读取单歌单有效曲目，`Update` 的 `playlistQueuedMsg` 分支逐条 `enqueue` 并
  用 `group` 时专属的 `playlist_queued` / `queue_all_in_queue` 提示。
- `appendVisibleIDsToQueue(ids)`（`queue.go`）是本地 / 歌单曲目层、分组视图与
  四个历史统计浮层共用的整批入队助手（一次快照、跳过空/重复/已在队列、`Queued N
  tracks` / `Already in the queue`）。
- `handleGroupAction` 的 `A`（上轮）同步收集内存中的组 ID 后调用助手；歌单列表
  的曲目不常驻内存，需要异步加载。

## 方案

1. `internal/tui/actions_playlist.go` 新增消息与命令：

   ```go
   // playlistListQueuedMsg carries the concatenated valid track IDs of every
   // visible playlist, in display order, loaded asynchronously for A.
   type playlistListQueuedMsg struct {
       ids []string
       err error
   }

   func (a *App) cmdQueueVisiblePlaylists(playlists []store.Playlist) tea.Cmd
   ```

   命令内（无 store 时返回空 `ids`）：按传入顺序遍历每个歌单
   `a.st.GetPlaylistTracks(pl.ID)`，依次追加曲目 ID；任一加载出错返回
   `playlistListQueuedMsg{err: err}`；不直接修改队列。
2. `Update` 新增 `case playlistListQueuedMsg`：`err != nil` 时用
   `playlist_load_error` 提示；否则 `a.appendVisibleIDsToQueue(msg.ids)`。空列表
   静默 no-op（`appendVisibleIDsToQueue` 已处理）；全部已在队列时提示
   `Already in the queue`，部分/全部新增时提示 `Queued N tracks` 并记录撤销快照。
   注意：`appendVisibleIDsToQueue` 在 `ids` 全为空时静默返回——若可见歌单存在但
   全部无曲目，与原 `group_queue_empty` 不同，这里保持静默 no-op（规格写入）。
3. `keys_playlist.go` 的 `handlePlaylistListAction` 增加 `case
   actionQueueAppendVisible:` 收集当前可见歌单（`playlistListViewLen()` /
   `playlistListAt(pos)`）并返回 `a.cmdQueueVisiblePlaylists(visible)`。
4. `keymap.go`：`actionQueueAppendVisible` scopes 追加 `scopePlaylistList`（已确认
   该作用域没有其他无条件 `A` 绑定；歌单列表搜索输入态走 `scopeInputSearch`
   不拦截）。
5. 文档：`go generate ./...` 重新生成 README 键位表；特性行补充；CHANGELOG。

## 取舍

- 复用 `appendVisibleIDsToQueue`（`Queued N tracks` / `Already in the queue`）
  而非 `playlist_queued` 的「from <name>」文案：一批歌单没有单一名称，与分组/浮层
  整批入队文案保持一致。
- 先收集全部歌单再一次性入队：只有一次队列变更通知与一次撤销快照（`u` 一次恢复
  整批）。
- 缺失曲目由 `GetPlaylistTracks` 的 INNER JOIN 天然跳过；歌单内重复曲目在
  `appendVisibleIDsToQueue` 的 `seen` 去重中跳过。

## 文档职责

行为契约写入 `openspec/specs/keybinding-system/spec.md`（MODIFIED 可见曲目整批入队
键位）与 `openspec/specs/playlist-management/spec.md`（ADDED 歌单列表整批入队）；
README 特性行更新；CHANGELOG 记录。
