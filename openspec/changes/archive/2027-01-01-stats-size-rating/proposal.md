# stats-size-rating（曲库统计补充大小、评分与最常播放字段）

## Why

`--stats` 与 `--stats-json` 是脚本了解曲库概况的入口，但信息不对称：JSON 已有 `total_size_bytes`，文本没有文件大小合计；评分功能上线后统计里没有评分分布与已评分数量；收听统计 JSON 有总播放次数但没有最常播放曲目与总曲目数。补齐这些字段能直接回答「曲库多大、多少首评过分、最常听什么」。

## What Changes

- `--stats` 文本在 `Tracks:` 之后新增 `Total size: <human size>` 行（复用 `library.FormatFileSize`，空库为 `0 B`），并在 `Play log entries:` 之后新增 `Rated: <N>/<total>`（评分大于 0 的曲目数）与 `Rating distribution: 5★ N, 4★ N, ..., 0★ N`（固定 0–5 六档、5★ 在前；空库全 0）。
- `--stats-json` 新增 `rated`（已评分曲目数）与 `rating_distribution`（键 `"0"`–`"5"` 到数量的对象，固定包含六个键）。
- `--listening-stats` 文本在摘要行（总时长之后）新增 `Tracks listened: <N>`，在排行前新增 `Top track: <艺术家><TAB><标题><TAB><次数>`（与 JSON `top_tracks` 同序、受 `--query` / `--days` / `--limit` 影响规则与既有一致）。
- README 命令行表与 CHANGELOG 同步；不新增命令行选项。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `cli-launcher`：曲库统计命令行、曲库统计 JSON 输出与收听统计命令行补充新字段。

## Impact

`cmd/music-tui/cli_stats.go`（`runStats`、`runStatsJSON`、`statsJSONResult`、`runListeningStats` 及共享统计计算）、既有统计测试期望、README、CHANGELOG。

## Non-Goals

- 不改变 `--stats-json` 既有字段名称与类型，不删除任何现有输出行。
- 不在 `--stats` 文本中打印最常播放曲目（由 `--top-played` 负责）。
- 不改变 TUI 统计浮层的布局。
