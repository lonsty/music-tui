# Proposal: queue-save-filtered

## Why

`--save-queue-playlist` 已在命令行支持 `--query` 过滤后另存队列；TUI 队列浮层（`4`）的 `s`（`queue.save_playlist`）却始终保存完整队列，忽略 `/` 过滤结果。用户在队列浮层里用搜索框筛选出想要的子集后按 `s` 期望保存的是当前看到的曲目（与 `w` 导出「当前显示条目」的行为一致，也与本轮之前的 CLI 扩展一致）。

## What Changes

- TUI 队列浮层 `queue.save_playlist`（`s`）在过滤生效时 SHALL 只把当前显示（过滤后）的队列条目按显示顺序保存为新歌单；未过滤时保持保存完整队列（包括缺失条目交由 store 跳过）。过滤后无可见条目或队列为空时提示 `queue_empty` 并不创建歌单。
- `queueSavedMsg` 仍使用 `Saved %d tracks to %s` 状态文案；新歌单名沿用本地化默认队列名（重名由 `CreatePlaylistFromTrackIDs` 自动加 ` (2)` 后缀）。
- 文档：README 播放队列行补充过滤后 `s` 仅保存可见条目；CHANGELOG。
- 规格：`playback-queue` 队列保存为歌单需求补充过滤语义与空结果场景。

## Capabilities

- `playback-queue`：队列浮层另存为歌单尊重当前过滤。

## Non-Goals

- 不改变 `w` 导出语义；不新增键位。
- 不改变 CLI `--save-queue-playlist`。
- 不持久化过滤查询。

## Impact

- `internal/tui/queue.go`、`README.md`、测试与 `openspec/specs/playback-queue/spec.md`。
