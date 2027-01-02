# Design

## 现状

- `dupGroups` 为 `library.DuplicateGroups(a.tracks)` 的稳定结果（按 艺术家/专辑/标题 身份排序），每组含 `Tracks` 与 `BestIndex`；`BestIndex` 由 `library.QualityOf(Format)` 选出，质量相同时取首个。
- 浮层显示层 `dupOrder` / `dupFiltered` 只重排/过滤分组索引，`duplicatesAt(pos)` 把可见行映射回组。
- 曲库持久化于 `tracks` 表；歌单行、播放历史、播放统计、播放日志、续播位置与 `lyrics_offset.*` 设置键以 `track_id` 引用曲目；`store.PruneMissing` 用 `orphanDeleteStatements()` 统一清理这些引用。队列存于 `queue_ids` / `queue_skipped` 设置键的 JSON 字符串数组。
- 删除曲目目前只能通过 `PruneMissing`（按路径集合）：可复用它完成“数据库行 + 孤儿引用”删除，传入期望保留的路径集合（其他所有曲目路径），或新增按 ID 的 `DeleteTracksByID`。后者更直接且不会误删同路径其他行（路径唯一）。

## 方案

1. **Store**：新增 `DeleteTracksByID(ids []string) (int, error)`：在单事务内 `DELETE FROM tracks WHERE id IN (...)`（分批 500），随后执行 `orphanDeleteStatements()`，返回删除的曲目行数；空 ids 返回 0。
2. **TUI 动作**：
   - 新增 `actionDuplicatesRemoveDuplicates`（`duplicates.remove_duplicates`），键 `X`，scope `overlayDuplicates`，group `groupObject`，label `hint_remove_duplicates`，desc `action_duplicates_remove_duplicates`，i18n 双语。
   - 新增确认态 `dupRemoveConfirm bool`（在打开/关闭浮层、排序、筛选、移动光标或其它动作时重置为 false）。
   - 第一次按 `X`：统计当前可见组中可移除副本数（每组 `len(Tracks)-1`，仅统计成员 ≥2 的组；无副本时直接提示无操作不进入确认态）。可移除 >0 时置 `dupRemoveConfirm=true`，状态栏显示 `Remove N duplicates? Press X again to confirm` 本地化提示（保留 2 秒自动清除？确认态需持续到下一次输入——因此不使用瞬态 statusMsg 或把 expiry 设为窗口 5 秒；采用与 quit 确认类似的 `dupRemoveArmedAt` + 状态栏确认提示，输入任何其它动作即解除）。
   - 第二次按 `X`（未超时）：
     - 收集每个可见组 `Tracks[i]`（`i != BestIndex`）的 ID，构造去重集合；
     - 调用 `cmdRemoveDuplicateTracks(ids)`（`tea.Cmd` 返回 `duplicatesRemovedMsg{ids, err}`）；
     - 在 Update 处理消息：从 `a.tracks` 过滤掉被删 ID，重建 `trackPosByID` / 过滤索引 / 分组，剔除 `queue_ids` 中被删 ID（`persistQueue`），清空跳过标记中的被删 ID，重建 `dupGroups` 与显示层并夹紧光标，关闭确认态，状态栏显示 `Removed N duplicate tracks`。
   - 超时（复用 5 秒撤销窗口常量）或任何其他动作/关闭浮层时取消确认态并提示过期（可选）。
3. **帮助 / README / golden**：注册键位后运行 `go generate ./...` 更新 README 键位表；重复曲目 golden 快照若包含新键位（帮助浮层 golden 会变化）则 `-update-golden` 重新生成。
4. **测试**：store 层 `DeleteTracksByID` 删除曲目与各类引用、保留其它曲目；TUI 层 `X` 第一次进入确认态且无改动、第二次删除可见组的非最佳副本（含过滤/排序/仅收藏时只保留可见组、不可见组不受影响）、队列剔除被删 ID 且顺序保持、无副本组提示、超时/取消确认不删除、帮助与 README 列出 `X` 及中英文描述、golden 更新。

## 取舍

- 只删曲库记录不删文件；文案明确为 `Remove duplicates`（保留最佳版本）。
- 确认态放在状态栏而非新浮层，保持重复浮层既有布局与键位空间，交互与全局退出确认一致（再次同键确认）。
- 删除不可撤销属于破坏性操作，二次确认是必要成本；不引入撤销快照（重建被删曲目需要重新扫描文件并打断现有撤销栈）。
