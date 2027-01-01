## Why

本地曲库有四种浏览层级（曲目 / 专辑 / 艺术家 / 曲风），但当前只在会话中保留：退出后重启总是回到曲目视图。成熟音乐库应用会记住上次浏览的分组维度。同时 `--session` / `--session-json` 无法查看已保存的本地视图。

## What Changes

- 新增设置键 `local_view`（值 `tracks` / `albums` / `artists` / `genres`，缺失或非法按 `tracks` 处理）：退出时保存本地浏览层级（下钻状态不保存，恢复为对应分组视图），启动时恢复并重建分组缓存；`--session` 与 `--session-json` 输出 `local_view`。
- 本地曲库在分组视图下按 `o` / `O` 循环排序时，视图切换仍保持现有行为；切换视图（`1` `2` `3` `0` 与 `o` 循环视图）立即持久化新的 `local_view`，无需等待退出。
- 文档：README 会话恢复功能行说明恢复本地浏览层级；CHANGELOG。

## Capabilities

- `settings-session`：会话持久化与恢复本地曲库浏览层级。
- `cli-launcher`：`--session` / `--session-json` 输出本地浏览层级。

## Non-Goals

- 不持久化下钻（组内）状态与分组光标位置；不持久化仅收藏筛选（已有独立键）。

## Impact

- `internal/store/settings_keys.go`、`internal/tui/new_app.go`、`app.go`、`state.go`、`groups.go`、`keys.go`、`cmd/music-tui/cli_history.go`、测试、`README.md`。
