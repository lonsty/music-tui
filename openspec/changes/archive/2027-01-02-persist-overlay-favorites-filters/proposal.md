# 持久化各浮层的仅收藏筛选

## Why

队列、最近播放、最常播放、重复曲目与收听统计浮层的 `F` 仅收藏筛选目前只存在于
会话内存中，关闭浮层或重启即丢失；而同一批浮层的隐藏跳过视图
（`queue_hide_skipped`）、排序字段、时间窗口以及歌单曲目层的仅收藏筛选都已持久化
并重启恢复。经常只关心收藏曲目的用户每次重新打开浮层或重启都要重新按 `F`，
与已有的偏好持久化体验不一致。

## What Changes

- 五个浮层的仅收藏筛选分别持久化到设置键 `queue_favorites_only`、
  `recent_favorites_only`、`top_played_favorites_only`、
  `duplicates_favorites_only`、`listening_stats_favorites_only`（`1` 开 / `0` 关，
  缺失或非法值回退关），启动时恢复并在打开浮层时重建过滤视图。
- 按 `F` 开关、`Esc` 清除仅收藏、以及数据级联清理（清空队列、反转 / 去重 /
  洗牌等重置队列过滤，清空历史 / 清空统计）同步写回设置；关闭浮层不再清除仅收藏
  状态，重新打开时保持；收藏集合加载或成员变更时照常重算过滤视图。
- 规格增量：`playback-queue`（队列浮层仅收藏筛选）、`playback-history`（浮层仅
  收藏筛选）；README 对应特性行与 CHANGELOG 同步。

## Capabilities

- `playback-queue`：队列浮层仅收藏筛选持久化。
- `playback-history`：最近播放 / 最常播放 / 重复曲目 / 收听统计浮层仅收藏筛选持久化。

## Non-Goals

- 不改变本地曲库 `favorites_only`、歌单曲目层 `playlist_favorites_only` 与队列
  `queue_hide_skipped` 的既有语义。
- 不持久化搜索查询、浮层光标或撤销快照。
- 不新增按键或设置面板字段。

## Impact

- `internal/store/settings_keys.go`
- `internal/tui/new_app.go`、`internal/tui/state.go`、`internal/tui/queue.go`、
  `internal/tui/recent.go`、`internal/tui/top_played.go`、`internal/tui/duplicates.go`、
  `internal/tui/listening_stats.go`、`internal/tui/keys.go`
- 相关测试、`README.md`、`CHANGELOG.md`、`openspec/specs/` 规格增量
