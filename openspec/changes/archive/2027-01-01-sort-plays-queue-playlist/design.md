# Design: sort-plays-queue-playlist

## 决策

- **共享排序入口**：`internal/tui/sort_order.go` 新增 `sortLocalTracksWith(tracks, order, desc, plays)` 纯函数：`order == library.SortPlayCount` 时调用 `library.SortTracksWithPlays(Desc)`，否则走既有 `SortTracks(Desc)`。本地曲库 `sortLocalTracks`、队列浮层排序、歌单曲目层排序都调用它，保证三处语义完全一致。
- **计数加载**：队列 `case actionQueueSort:` 与歌单曲目层 `actionPlaylistSort:` 切换到 `plays`（字段由 `NextSortOrder` 变为 `SortPlayCount`）时返回 `a.cmdLoadPlayCounts()`；收到 `weightedCountsLoadedMsg` 时除本地曲库外无需额外重排（队列/歌单列表排序是显式按键触发的，下一次按键会用新缓存），但本地曲库仍在 `needsPlayCounts()` 时 `resyncPlayCountsOrder()`。
- **统计失效**：`cmdClearPlayStats` / `cmdRemovePlayStats` / `cmdRestorePlayStats` 改为返回 `playCountsDirtyMsg{}`。`Update` 的 `playCountsDirtyMsg` 分支已有逻辑：当 `needsPlayCounts()` 或 `playModeWeighted` 时清空 `playCounts` 并重新加载。除此之外（在 `plays` 排序且本地曲库显示时）触发重排。
- **歌单曲目层**：排序使用传入 `a.playCounts`；加载计数在 `weightedCountsLoadedMsg` 中若当前处于歌单曲目层且 `plSortOrder == SortPlayCount` 则重排 `plTracks`？歌单排序会持久化写回，异步自动重排会意外改写歌单顺序，因此只在按键触发时读取当前缓存；若缓存为空则本次排序全部视为未播放，加载完成后不再自动改写歌单顺序（避免后台意外持久化）。队列浮层排序同样只在按键时应用。

## 备选方案

- 在队列/歌单排序入口同步查库：阻塞 UI goroutine，放弃。
- 异步加载完成后自动重排并持久化歌单：会未经用户按键改写歌单，放弃；文档中说明切换到 `plays` 时使用已加载的计数快照。

## 文档职责

用户文档 `README.md` 排序行；行为契约 `openspec/specs/playback-queue/spec.md` 与 `playlist-management/spec.md`。
