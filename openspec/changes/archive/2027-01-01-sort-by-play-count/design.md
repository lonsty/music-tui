# Design: sort-by-play-count

## 决策

- **播放次数作为外部键注入**：`library.Track` 保持纯标签/文件属性，不把统计字段塞进曲目结构；新增 `SortTracksWithPlays(tracks, order, desc, plays)` 统一入口，旧 `SortTracks` / `SortTracksDesc` 委托它并传 nil map，所有调用方零破坏。
- **共享一次查询**：`store.TrackPlayCounts()` 单条 `SELECT track_id, play_count FROM track_stats WHERE play_count > 0` 返回 `map[string]int`；TUI 复用现有 `cmdLoadPlayCounts`（改调该函数），CLI 在每个 `--sort-by` 入口按需加载一次（仅当排序字段为 `plays` 时查询）。
- **排序语义**：默认降序（次数多的在前，同次数回退默认艺术家/专辑顺序）；`--sort-desc` / `O` 倒序时已播放曲目升序排列、未播放曲目仍排最后；全部次数为 0 时退化为默认顺序。
- **缓存**：`TrackPlayCounts` 结果按库版本缓存，曲目重扫/写入后失效；TUI 同步完成/删曲/清理后清空缓存并重新排序。
- **TUI 排序同步**：`App.sortLocalTracks` 在 `sortOrder == SortPlayCount` 时使用 `a.playCounts`；启动/扫描完成/切到播放次数排序/权重计数加载后，若处于 `SortPlayCount` 需异步加载并重排；顺序字段同步到设置 `sort_order=plays`。

## 备选方案

- 在 `Track` 上加 `PlayCount` 字段并在 `AllTracks` JOIN `track_stats`：会改变所有曲库加载路径与 JSON 输出，收益低，放弃。
- 新增独立键位循环播放次数：与 `o` 循环冲突且增加记忆负担，放弃。

## 文档职责

用户文档：README 排序行与 `--sort-by` 帮助行；行为契约：`openspec/specs/library-browsing/spec.md` 与 `cli-launcher/spec.md`。
