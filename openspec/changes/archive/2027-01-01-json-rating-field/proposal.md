# json-rating-field（CLI 曲目 JSON 统一输出评分）

## Why

上一轮为曲目引入 0–5 星评分后，只有 `--track-info-json` 输出了 `rating` 字段，其余曲目级 JSON 输出（搜索、歌单曲目、队列、历史、最常播放、缺失文件、重复报告、播放日志）仍缺少评分，脚本与外部工具无法按评分处理这些列表；同时曲目级 JSON 结构的 `duration_ms`、`format` 等字段完整，加入 `rating` 才能保持一致的曲目模型。

## What Changes

- 所有曲目级 JSON 对象在保留原有字段的基础上统一新增整数 `rating` 字段（0–5，未评分为 0）：`--search-json`、`--list-tracks-json`、`--playlist-tracks-json`、`--list-favorites-json`、`--playlist-diff-json`、`--queue-json`（仅存在于曲库的条目）、`--history-json`、`--top-played-json`、`--missing-files-json`、`--duplicate-report-json`（组成员）、`--play-log-json`、`--session-json`（`last_track`）。
- 不改变任何文本输出、字段顺序语义与既有字段名称；`--lyrics-export-json` 与 `--list-lyrics-offsets-json` 不属于曲目列表输出，保持不变。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `cli-launcher`：新增「曲目 JSON 输出统一包含评分」要求，约束各曲目级 JSON 输出的 `rating` 字段。

## Impact

`cmd/music-tui`（`cli_library.go`、`cli_playlist.go`、`cli_queue.go`、`cli_history.go`、`cli_stats.go` 的 JSON 结构体与构造处）、README 命令行表中相关 JSON 模式说明、CHANGELOG；`internal/store` / `internal/library` / TUI 无需改动（评分已在 `library.Track` 上随各查询加载）。

## Non-Goals

- 不新增 CLI 标志或修改参数校验。
- 不向文本输出或 M3U/CSV 导出添加评分列。
- 不改变 `--track-info-json` 已有字段顺序。
