# Design

- **队列隐藏跳过持久化**：`store.KeyQueueHideSkipped = "queue_hide_skipped"`；`restoredPrefs.qHideSkipped bool` 在 `restorePreferencesMap` 读 `== ValFavoritesOnlyYes` 并写入 `QueueState.qHideSkipped`。`toggleQueueHideSkipped` 在开 / 关两路都 `saveSetting`（用 `sortDescValue` 写 `"1"`/`"0"`）；`clearQueueFilter` 若原先隐藏则写 `"0"`；随机 / 去重 / 反转 / 裁剪 / 排序 / 清空等已有清过滤路径同步写 `"0"`（封装 `clearQueueHideSkippedSetting()` 或复用 helper）；`actionQueueOpen` 恢复后调用 `refreshQueueFilter()` 重建 `qFiltered`。`queue.undo_clear` 恢复时沿用当前隐藏标记并按需重建。
- **浮层仅收藏筛选**：
  - 各浮层状态组新增 `rFavoritesOnly` / `tpFavoritesOnly` / `dupFavoritesOnly` / `lsFavoritesOnly` bool。判定函数 `favoriteID(id)` 使用 `favoriteSetReady && favoriteSet[id]`。
  - 过滤组合：最近播放与最常播放的基础索引函数（`recentBaseIndices` / `topPlayedBaseIndices`）在返回窗口索引后，若仅收藏开启则再按曲目 ID 过滤；`refreshRecentFilter` / `refreshTopPlayedFilter` / `applyRecentFilter` / `applyTopPlayedFilter` 在查询为空但仅收藏开启时也通过同一基础索引集（`rFiltered`/`tpFiltered` 始终非 nil 以便索引映射到基础集），或引入 `recentBaseIndices` 已在无查询时生效：简化方案是在 `recentBaseIndices` 应用仅收藏，并且 `recentViewLen`/`recentIndexOf` 在 `rFiltered == nil` 时、仅收藏开启时用 `recentBaseIndices()`（需要缓存切片：`rFiltered` 也可作为仅收藏结果）。统一做法：`applyRecentFilter` / `applyTopPlayedFilter` / `applyDuplicatesFilter` / `applyListeningStatsFilter` 在 `query=="" && !favOnly` 时清除过滤索引并把选择还原，否则按 `query` + `favOnly` 重建。`recentMatches`、`topPlayedMatches`、`duplicatesGroupMatches` 的命中判定追加 `!a.overlayFavOnly || a.favoriteID(id)`。
  - 重复曲目：`duplicatesGroupMatches(gidx, raw)` 改为接受仅收藏条件；组内任一成员收藏即可保留（与 `duplicatesGroupLike` 的任意成员收藏语义一致）。
  - 收听统计：`AggregateListeningStatsWithPlaysTop` 不直接改；在 TUI 的 `listeningStatsVisibleRows()` 后由 `recomputeListeningStats` 传入过滤后的 `lsTracks`（仅收藏开启时只保留收藏曲目，播放日志中非收藏曲目自动匹配不到而被忽略），从而汇总、每日、星期、小时、连续天数、排行与导出同步重算；`handleListeningStatsAction` 增加 `actionFavoritesOnly` → `toggleListeningStatsFavoritesOnly()`；`listeningStatsFilterVisible` 包含仅收藏，`Esc` 顺序为先清搜索、再清仅收藏、再关闭；`clearListeningStatsFilter` 仅清查询，新增 `clearListeningStatsFavoritesOnly`；`closeOverlay` 重置。
  - `keymap.go` 中 `actionFavoritesOnly` 的 `allScopes` 增加 `scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats`；`actionClearFilter` 条件启用函数改用 `recentFilterVisible` 等（已包含仅收藏）。桌面搜索输入态（`scopeInputSearch`）的 `Esc` 在 `handle*SearchAction` 的 `actionSearchCancel` 中保持仅清搜索（搜索输入态只处理输入）。
  - 渲染：最近 / 最常播放 / 重复曲目 / 收听统计浮层标题在仅收藏开启时显示 `favoritesOnlyChip`（复用 `favorites_only_chip` 文案与 `F` chip，仅当 `favoriteSetReady` 后生效或始终显示）；无结果显示空态沿用搜索无结果文案或用新 key `overlay_favorites_empty`（`No favorites in this list` / `收藏中没有曲目`）——有查询用 `no_search_results`，仅收藏且无查询用 `overlay_favorites_empty`。
  - 收藏集合加载 `favoritesSetLoadedMsg` 与收藏变更 `favoritesGroupChangedMsg`/`favoriteChangedMsg` 时，对四个浮层各调用 `refresh*Filter()`（必要时重建 `dupFiltered`）并夹紧光标。
  - 关闭浮层时重置各自 `*FavoritesOnly`（与搜索过滤一致）。
- **文案**：`favorites_only_on` / `favorites_only_off` 复用；若需空态新增 `overlay_favorites_empty`。

## 文档职责

行为契约进入 `openspec/specs/`（playback-queue、playback-history、keybinding-system、library-browsing）；用户说明更新 `README.md` 功能表；`CHANGELOG.md` 记录两条 Added。
