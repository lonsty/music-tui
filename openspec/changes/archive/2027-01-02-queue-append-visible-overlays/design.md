# Design

## 现状

- `queue.append_visible` 只在 `scopeLocalTracks` 与 `scopePlaylistTracks` 绑定到
  `A`，由 `handleSharedTrackListAction` 调 `appendVisibleToQueue(ctx)` 逐条
  `a.enqueue(id, false)`，先 `captureQueueUndo(undoQueueEnqueueOp)`、统计新增数，
  新增 0 时提示 `queue_duplicate` 且不覆盖快照，成功时 `commitQueueUndo` 并提示
  `queue_added_many`。
- 浮层已有单条 `e` / `E` 与 `w` 导出可见集合的辅助函数：`recentDisplayedTracks()`、
  `topPlayedDisplayedTracks()`、重复曲目 `duplicatesBestTracks()`（`w` 导出用）、
  收听统计 `store.ListeningStatsTracksWithPlays(visibleRows, filteredTracks, lsQuery,
  playsLookup)`、队列浮层 `queueIDAt(pos)` / `queueViewLen()`。

## 方案

1. `internal/tui/queue.go` 新增共享助手：

   ```go
   func (a *App) appendVisibleIDsToQueue(ids []string)
   func (a *App) appendVisibleTracksToQueue(tracks []library.Track)
   ```

   `appendVisibleIDsToQueue` 与 `appendVisibleToQueue` 同语义（空输入静默 no-op、
   `enqueue(id, false)` 跳过已在队列、新增 0 时保留原撤销快照并提示重复、成功时
   `commitQueueUndo` + `queue_added_many`），并跳过空 ID 与列表内重复；
   `appendVisibleTracksToQueue` 过滤空 ID 与 `a.findTrackByID(id) == nil`（不在曲库
   的历史/统计快照曲目不入队，与单条 `e` 的缺失检查一致）后收集 ID 调用前者。
   `appendVisibleToQueue(ctx)` 改为收集 `ctx` 可见 ID 后调用同一助手，避免两份逻辑
   漂移。
2. 各浮层在 `handleXxxAction` 中新增 `case actionQueueAppendVisible`：
   - 最近播放：`appendVisibleTracksToQueue(a.recentDisplayedTracks())`；
   - 最常播放：`appendVisibleTracksToQueue(a.topPlayedDisplayedTracks())`；
   - 重复曲目：`appendVisibleTracksToQueue(a.duplicatesBestTracks())`；
   - 收听统计：同 `actionListeningStatsExport` 的 `store.ListeningStatsTracksWithPlays(...)`。
3. `keymap.go`：把 `actionQueueAppendVisible` 的 scopes 扩展为
   `scopeLocalTracks, scopePlaylistTracks, scopeOverlayRecent, scopeOverlayTopPlayed,
   scopeOverlayDuplicates, scopeOverlayListeningStats`；浮层搜索输入子作用域
   （`*Search`）与队列浮层沿用现有行为，不绑定 `A`（队列可见条目都已在队列中，
   整批入队恒为空操作）。
4. 文档：`go generate ./...` 重新生成 README 键位表；更新特性行与 CHANGELOG。

## 取舍

- 重复曲目采用「最佳成员」集合（与 `w` 导出一致），避免把同一首歌的所有副本
  重复入队；如需全部成员可逐组 `e`。
- 不在搜索输入态拦截 `A`（保持文本输入可输入大写 A）。

## 文档职责

行为契约写入 `openspec/specs/keybinding-system/spec.md`（MODIFIED 可见曲目整批入队键位）
与 `playback-history/spec.md`（ADDED 历史与统计浮层整批入队）；
README 特性行更新；CHANGELOG 记录。
