# 队列移除跳过条目（TUI `Y` 与 CLI `--queue-remove-skipped`）

## Why

队列允许用 `h` / `--queue-skip` 把不想播的条目标记为跳过，TUI 有 `U` 清除标记、
`X` 移除缺失、`m` 把缺失移至末尾，却没有「把已标记跳过的条目从队列中移除」的
直接操作；用户只能逐条用 `x` 删除或先用 `--exclude-skipped` 导出再重建队列。
CLI 同样缺少对称的模式。参考常见播放器「移除已跳过条目」的清理流程，本轮补齐。

## What Changes

- TUI 队列浮层新增动作 `queue.remove_skipped`，绑定到队列作用域的 `Y`：移除所有
  被标记跳过的队列条目并清空 `queue_skipped`，写回持久化 `queue_ids`，刷新当前
  搜索 / 隐藏跳过视图，游标尽量停留在原选中条目上；纳入 5 秒 `queue.undo_clear`
  撤销快照（`u` 恢复原顺序与跳过标记）；没有跳过条目时不改动队列、快照与持久化
  值并显示本地化无操作提示。提示文案 `Removed %d skipped tracks from the queue`
  / `No skipped entries to remove`（中文对应）。
- CLI 新增 `--queue-remove-skipped` 模式：从持久化队列移除 `queue_skipped` 标记的
  条目并把 `queue_skipped` 写空，打印 `Removed N skipped tracks from the queue`；
  `--dry-run` 只打印 `Would remove N skipped tracks from the queue` 不写库；与其他
  一次性模式组合时退出码 2。
- 规格增量：`playback-queue`（移除跳过条目行为）与 `keybinding-system`（`Y`
  键位）；README 生成快捷键表、特性行、CLI 表，CHANGELOG 与测试同步更新。

## Capabilities

- `playback-queue`：队列跳过条目的移除与撤销、CLI `--queue-remove-skipped`。
- `keybinding-system`：队列浮层 `Y` 键位注册、帮助与 README 生成表。

## Non-Goals

- 不改变跳过标记的持久化格式与既有 `U`（仅清标记）/`x`（单条移除）语义。
- 不改变 `--exclude-skipped` 等只读/导出旗标的行为。
- 不新增其他键位，不调整队列排序与隐藏跳过持久化逻辑。

## Impact

- `internal/tui/keymap.go`、`internal/tui/queue.go`、`internal/tui/state.go`、
  `internal/tui/i18n.go`、`internal/tui/render_overlays.go`
- `cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_queue.go`、`cmd/music-tui/main.go`
- `README.md`、`CHANGELOG.md`、规格文件与测试、golden 帮助快照。
