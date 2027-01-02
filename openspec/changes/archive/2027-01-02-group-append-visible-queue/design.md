# Design

## 现状

- `queue.append_visible`（`A`）目前绑定在 `scopeLocalTracks`、`scopePlaylistTracks`
  与最近播放 / 最常播放 / 重复曲目 / 收听统计浮层；实现统一走
  `appendVisibleIDsToQueue(ids []string)`（`queue.go`），单次撤销快照、跳过已在
  队列与列表内重复、`Queued N tracks` / `Already in the queue` 反馈。
- 分组视图由 `handleGroupAction` 处理（`groups.go`），`activeGroups()` 返回当前视图
  （专辑 / 艺术家 / 曲风）经格式偏好、搜索、时间窗口与仅收藏过滤后的分组列表，
  每个 `trackGroup{Key, Title, Subtitle, IDs []string}` 的 `IDs` 即组内曲目 ID
  （已按显示顺序排列）。
- `I` / `H` 单组入队先过滤 `findTrackByID(id) != nil` 再 `enqueue`。

## 方案

1. `internal/tui/groups.go` 的 `handleGroupAction` 增加：

   ```go
   case actionQueueAppendVisible:
       if len(groups) == 0 {
           return nil
       }
       ids := make([]string, 0, len(groups)*2)
       for _, g := range groups {
           for _, id := range g.IDs {
               if id != "" && a.findTrackByID(id) != nil {
                   ids = append(ids, id)
               }
           }
       }
       a.appendVisibleIDsToQueue(ids)
       return nil
   ```

   空分组列表直接返回（不触碰队列与状态栏），与本地/歌单曲目层「可见列表为空时静默
   no-op」一致。组内曲目已按格式偏好 / 时间窗口过滤（`rebuildGroups` 使用
   `filteredIdxs` / `formatPref`），因此收集的就是当前视图可见的曲目集合。
2. `internal/tui/keymap.go`：`actionQueueAppendVisible` 的 scopes 追加
   `scopeGroup`（`scopeLocalGroups` 仅与 `scopeGroup` 成对出现于 `activeScopes`，
   键位解析按 `scopeGroup` 注册即可；对照 `actionQueueGroupAppend` 仅绑定
   `scopeGroup`）。检查 `TestGroupScopeHasNoTracklistLeak`：分组视图不得解析
   `e` / `E` 到曲目列表动作，`A` 不属于该限制；`TestValidate` 无同作用域重复
   无条件键（`scopeGroup` 现有键位无 `A`）。
3. 文档：`go generate ./...` 重新生成 README 键位表；README 浏览视图特性行补充；
   CHANGELOG 添加 Added 条目。

## 取舍

- 按「全部可见分组 → 组内顺序」展开为一个 ID 列表，与 `W`（导出全部可见分组）
  的分组顺序语义一致；不做分组间去重之外的额外排序。
- 过滤隐藏的分组与组内隐藏曲目不参与整批入队（与视图可见集合一致）。
- 撤销后恢复入队前的队列顺序与跳过标记（复用 `appendVisibleIDsToQueue` 的快照）。

## 文档职责

行为契约写入 `openspec/specs/keybinding-system/spec.md`（MODIFIED 可见曲目整批入队
键位）与 `openspec/specs/library-browsing/spec.md`（ADDED 分组视图整批入队）；
README 特性行更新；CHANGELOG 记录。
