# Proposal: sort-by-play-count

## Why

曲库已持久化每首曲目的累计播放次数（`track_stats.play_count`），但本地曲库排序循环里没有「播放次数」这一维度；用户想从「最常听」角度浏览或整理曲库时只能在 `6` 最常播放浮层里看前若干首，无法把整个本地曲库（含分组视图、搜索过滤结果）按播放次数排序。成熟音乐播放器（foobar2000、MusicBee、Apple Music）都把播放次数作为内置可排序字段。本轮在共享排序链路（`library.SortOrder` + TUI 循环 + 全部 CLI `--sort-by` 模式）中新增 `plays` 排序，并让本地曲库排序能在启动与同步后自动加载播放次数。

## What Changes

- `library.SortOrder` 新增 `SortPlayCount`（键 `"plays"`），插在 `SortGenre` 之后、`SortOrderCount` 之前；`SortOrderKey` / `ParseSortOrder` / `NextSortOrder` 支持；`SortTracks` / `SortTracksDesc` 按播放次数降序（未播放的排最后，次数相同回退默认艺术家/专辑顺序；倒序时已播放的按次数升序、未播放仍排最后）。
- 播放次数不是 `Track` 字段，由调用方注入：新增 `library.SortTracksWithPlays(tracks, order, plays map[string]int)` 与 `SortTracksWithPlaysDesc`，其它排序委托现有实现；`SortTracks` 对 `SortPlayCount` 等价于空 map（全部 0 → 保持默认顺序）。
- 新增 `library.PlayCounts` 辅助不必要；store 已有 `TrackPlayCounts()`? 没有则新增 `store.TrackPlayCounts() (map[string]int, error)` 一次查询 `SELECT track_id, play_count FROM track_stats WHERE play_count > 0`，供 TUI 与 CLI 复用。
- TUI：`App.sortLocalTracks` 在 `sortOrder == SortPlayCount` 时使用 `a.playCounts`（现有 weighted shuffle 已加载该 map）；启动/扫描完成/切到播放次数排序/权重计数加载后，若处于 `SortPlayCount` 需异步加载并重排；`sortOrderLabel` 增加文案 `sort_plays`（中英文）。
- CLI：`--sort-by plays` 对所有 `--sort-by` 模式生效：`sortTracksByField` 系列改为加载播放次数后调用 `SortTracksWithPlays`；`--sort-playlist` / `--sort-queue` / `--sort-queue` 等直接调用 `library.SortTracks` 的路径也切换；`validSortByField` 增加 `plays`；帮助文本列出 `plays`。
- 文档：README 排序行与 `--sort-by` 帮助行说明 `plays`；CHANGELOG 条目。
- 规格：`library-browsing` 排序切换需求加入播放次数；`keybinding-system` 如涉及排序说明同步；`cli-launcher` 排序命令行需求补充 `plays` 字段及场景；`playback-history` 说明累计播放次数参与排序。

## Capabilities

- `library-browsing`：本地曲库排序切换（MODIFIED）新增播放次数排序。
- `cli-launcher`：歌单排序命令行 / 队列排序命令行 / 搜索等 `--sort-by` 公共需求（MODIFIED）补充 `plays`。
- `playback-history`：累计播放次数（MODIFIED/ADDED）说明可被排序消费。

## Non-Goals

- 不改变 `6` 最常播放浮层的排序字段循环与时间窗口。
- 不改变加权随机权重公式。
- 不新增独立键位，仍用 `o` 循环 / `O` 倒序。

## Impact

- `internal/library/sort.go`、`internal/store/history.go`（或 `db.go`）、`internal/tui/sort_order.go`、`internal/tui/model.go`、`internal/tui/i18n.go`、`internal/tui/update.go`、`cmd/music-tui/cli_library.go`、`cli_common.go`、`cli_playlist.go`、`cli_queue.go`、`cli_args.go`、`README.md` 及相关测试与规格。
