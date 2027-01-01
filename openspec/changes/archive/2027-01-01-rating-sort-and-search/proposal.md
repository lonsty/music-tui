# rating-sort-and-search（评分排序与评分搜索前缀）

## Why

曲目评分已能写入，但用得上的场景不足：最近播放 / 最常播放浮层和 `--sort-by-field` 无法按评分排列，搜索也无法按评分筛选（如只看 4 星及以上、排除未评分）。成熟音乐播放器（MusicBee、foobar2000）都把评分作为排序字段和查询条件。

## What Changes

- 最近播放浮层 `replay.sort` 与最常播放浮层 `top_played.sort` 的循环在曲风之后新增评分排序：已评分曲目从高到低，未评分排最后；`O` 倒序时已评分从低到高、未评分仍排最后（与曲库评分排序语义一致），支持撤销快照与关闭恢复默认。
- CLI `--sort-by-field` 新增 `rating` 字段，用于 `--history[-json]` / `--top-played[-json]`；已评分从高到低、未评分最后，`--sort-desc` 时已评分从低到高、未评分仍最后。
- 共享搜索新增评分前缀 `r:`：`r:N` 精确匹配 N 星，`r:>=N` / `r:>N` / `r:<=N` / `r:<N` 区间比较（0–5 截断），`-r:...` 排除；对所有使用共享搜索的表面（TUI 曲库 / 分组 / 歌单 / 浮层 / 添加面板与全部 CLI `--search` / `--query` 模式）生效。
- 搜索帮助文案、占位符、README 与 CHANGELOG 同步。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `playback-history`：最近播放与最常播放排序循环加入评分。
- `cli-launcher`：历史 / 最常播放命令行排序字段加入 `rating`，搜索语义说明补充 `r:`。
- `library-browsing`：搜索语义统一新增评分前缀 `r:`。

## Impact

`internal/library/search.go`（`SearchFieldRating`、`r:` 解析与匹配）、`internal/tui/recent_top_sort.go`、`internal/tui/state.go`（排序枚举）、`internal/tui/i18n.go`、`cmd/music-tui/cli_history.go`、`cmd/music-tui/cli_args.go`（校验与补全候选）、README、CHANGELOG。

## Non-Goals

- 不改变曲库 `o` 排序循环已有的 `rating` 项语义。
- 不在曲目列表行内显示星级。
- 不对歌单名称 / 设置列表的名称过滤引入评分语义（这些列表没有曲目评分）。
