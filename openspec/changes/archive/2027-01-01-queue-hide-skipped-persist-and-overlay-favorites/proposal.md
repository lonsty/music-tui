## Why

1. 队列浮层的「隐藏跳过条目」视图（`M`）在关闭浮层或重启后丢失，用户每次重新打开都要再按一次。
2. 最近播放（`5`）、最常播放（`6`）与重复曲目（`7`）浮层只有搜索过滤，缺少与本地曲库 / 歌单曲目 / 队列一致的「仅收藏」筛选；而收听统计已能显示收藏标记，却无法只看收藏曲目。
3. 以上两个交互缺口都可在现有统一过滤架构内补齐，且能复用 `favoriteSet` 与 `F` 键位。

## What Changes

- 队列浮层的 `M` 隐藏跳过筛选持久化到设置键 `queue_hide_skipped`（`1` 开 / `0` 关，缺失或非法回退关），切换、`Esc` 清除与过滤器级联清除时写回，重启与重开浮层时恢复，重新计算过滤视图。
- 最近播放、最常播放与重复曲目浮层新增 `F`（`library.only_favorites`）仅收藏筛选：只保留收藏集合中的曲目（重复组任一成员在收藏中即保留），可与 `/` 搜索和 `d` 时间窗口叠加，标题显示 `仅收藏` 标签，状态栏给出开 / 关提示，`Esc` 先清除搜索再清除仅收藏再关闭，关闭浮层清除仅收藏（不持久化，与这三个浮层的搜索过滤一致）。收藏集合加载或收藏变更后重算。
- 收听统计浮层在 `F` 键上复用仅收藏筛选：只统计收藏曲目的播放日志并同步重算排行（不持久化，关闭清除）。

## Capabilities

- 修改 `playback-queue`：隐藏跳过筛选持久化。
- 修改 `playback-history`：最近播放 / 最常播放 / 重复曲目 / 收听统计浮层仅收藏筛选。
- 修改 `keybinding-system`：`library.only_favorites` 作用域扩展。
- 修改 `library-browsing`：本地库 / 歌单仅收藏筛选不受影响（记录不冲突）。

## Impact

- 代码：`internal/store/settings_keys.go`、`internal/tui/queue.go`、`internal/tui/state.go`、`internal/tui/new_app.go`、`internal/tui/keymap.go`、`internal/tui/recent.go`、`internal/tui/top_played.go`、`internal/tui/duplicates.go`、`internal/tui/listening_stats.go`、`internal/tui/render_overlays.go`、`internal/tui/render_listening_stats.go`、`internal/tui/keys.go`、`internal/tui/i18n.go`。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals

- 不改变本地曲库 `favorites_only` 与歌单 `playlist_favorites_only` 的持久化语义。
- 不把浮层仅收藏筛选持久化（保持与浮层搜索过滤一样的会话内状态）。
- 不改变 CLI 行为。
