# Design

## 现状

- `qFavoritesOnly` / `rFavoritesOnly` / `tpFavoritesOnly` / `dupFavoritesOnly` /
  `lsFavoritesOnly` 是会话内存字段；`closeOverlay()` 在关闭队列、最近播放、最常
  播放、重复曲目、收听统计浮层时把它们重置为 `false`，`Esc` 清除过滤路径以及队列
  操作级联清理路径也会重置；不写设置。
- 对照：`queue_hide_skipped` 通过 `setQueueHideSkipped(on, persist)` 写入设置并在
  `restorePreferencesMap` / `NewApp` 恢复，关闭浮层保持状态；歌单曲目层的
  `playlist_favorites_only` 同理。

## 方案

1. `internal/store/settings_keys.go` 新增五个键常量及注释：
   `KeyQueueFavoritesOnly = "queue_favorites_only"`、
   `KeyRecentFavoritesOnly = "recent_favorites_only"`、
   `KeyTopPlayedFavoritesOnly = "top_played_favorites_only"`、
   `KeyDuplicatesFavoritesOnly = "duplicates_favorites_only"`、
   `KeyListeningStatsFavoritesOnly = "listening_stats_favorites_only"`。
   值沿用 `store.ValFavoritesOnlyYes` / `No`（`"1"` / `"0"`），通过已有的
   `sortDescValue(bool)` 输出。
2. `new_app.go`：`restoredPrefs` 增加 `qFavoritesOnly`、`rFavoritesOnly`、
   `tpFavoritesOnly`、`dupFavoritesOnly`、`lsFavoritesOnly`；
   `restorePreferences` 的 `loadSettingMap` 键列表加入五个键；
   `restorePreferencesMap` 用 `== store.ValFavoritesOnlyYes` 解析（缺失、bogus 均
   为 `false`）；`NewApp` 把它们写入 `QueueState` / `RecentState` /
   `TopPlayedState` / `DuplicatesState` / `ListeningStatsState`。
3. 各浮层新增写入助手（与 `setQueueHideSkipped` 同构）：

   ```go
   func (a *App) setQueueFavoritesOnly(on, persist bool) // persist 时 saveSetting
   ```

   或在已有 toggle / clear 函数中直接 `a.saveSetting(key, sortDescValue(on))`
   （`saveSetting` 在 `st == nil` 时为空操作，测试无需 store）。toggle 写新值；
   `clearRecentFilter` / `clearTopPlayedFilter` / `clearDuplicatesFilter` /
   `clearListeningStatsFilter` / `clearQueueFilter` 清除仅收藏时写 `"0"`；
   队列操作级联清理（入队、移除、去重、反转、洗牌、清空、缺失置后、跳过清理等
   现有 `qFavoritesOnly = false` 处）统一改为调用写回的助手，写 `"0"`；
   `actionReplayClear`（清空历史）与 `actionTopPlayedClear`（清空统计）重置时写
   `"0"`。
4. `closeOverlay()`：不再把五个浮层的仅收藏标志清零（与隐藏跳过、排序偏好、时间
   窗口一致），仅清理会话级派生数据（`rFiltered` / `tpFiltered` / `dupFiltered` /
   `lsRows` / `lsTracks` / `lsQuery` 等）。重新打开时既有路径会重建：
   队列 `refreshQueueFilter`、最近播放 `refreshRecentFilter`、最常播放
   `recomputeTopPlayedWindow`、重复曲目 `applyDuplicatesFilter`、收听统计
   `recomputeListeningStats`。
5. `Esc` 语义保持不变：有查询先清查询，再次 `Esc` 清仅收藏并写回 `"0"`，最后
   `Esc` 关闭浮层。

## 取舍

- 每浮层独立设置键：与排序偏好 / 时间窗口的逐浮层持久化一致，互不影响。
- 关闭浮层保留已开启的仅收藏：与 `queue_hide_skipped` 行为对齐，满足「退出并重启
  后仍保持」；用户想恢复正常列表可再按 `F` 或 `Esc` 清除（会写回 `0`）。
- `state.go` 中相关字段注释从 “session-only; cleared when the overlay closes”
  更新为 “persisted to <key>”。

## 文档职责

行为契约写入 `openspec/specs/playback-queue/spec.md` 与
`openspec/specs/playback-history/spec.md`；README 特性行更新；CHANGELOG 记录。
