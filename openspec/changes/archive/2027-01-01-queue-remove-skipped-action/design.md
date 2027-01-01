# Design

## TUI 动作

- 新常量 `actionQueueRemoveSkipped ActionID = "queue.remove_skipped"`，在
  `keyBindings` 绑定 `Y`，作用域 `scopeOverlayQueue`，`groupObject`，rank 47，
  label `hint_queue_remove_skipped`（`Remove skipped` / `移除跳过`），desc
  `action_queue_remove_skipped`（`Remove queue entries marked skipped` /
  `移除队列中已标记跳过的条目`）。`Y` 目前在全局与队列作用域均未占用。
- `handleQueueAction` 新增分支调用 `removeQueueSkipped()`：
  - 统计队列中仍被标记跳过的条目数（`queueHiddenCount` 同口径）；为 0 时设置
    `queue_remove_skipped_none` 提示并返回，不改快照与持久化值。
  - 记录游标条目 ID，`captureQueueUndo(undoQueueRemoveSkippedOp)`，过滤 `a.ids`
    保留未跳过条目，`a.skipped = nil`，`commitQueueUndo(snap)`（内部
    `persistQueue` 写 `queue_ids` / 清空 `queue_skipped`）。
  - `refreshQueueFilter()` 后把游标定位到原选中条目（仍在过滤视图内时），否则
    夹紧；`keepQueueCursorVisible()`；状态提示 `queue_remove_skipped`（`%d`）。
- `undoQueueRemoveSkippedOp` 加入 `undoQueueClear` 的 `expected` 校验分支
  （其余队列变更后旧快照失效）。撤销恢复 `ids` 与 `skipped` 并持久化，既有
  `refreshQueueFilter` / 游标恢复逻辑直接复用。
- 隐藏跳过视图保持开启（与 `U` 清除标记的行为一致）：移除后不再有隐藏条目，
  标题隐藏计数芯片按计数为 0 自动不显示。
- i18n：`hint_queue_remove_skipped`、`action_queue_remove_skipped`、
  `queue_remove_skipped`、`queue_remove_skipped_none`（EN/ZH 各 4 条）。
- README 快捷键表由 `go generate ./...` 重新生成，golden 帮助快照随注册表更新。

## CLI 模式

- `cliArgs` 新增 `queueRemoveSkipped bool`，标志定义
  `--queue-remove-skipped`；校验阶段与 `--clear-queue` / `--queue-prune` 等同样
  加入互斥列表与 `--dry-run` 允许列表；`main.go` 在 `queuePrune` 前分派到
  `runQueueRemoveSkipped`。
- `runQueueRemoveSkipped(st, dryRun, stdout, stderr)`：
  - 读取 `queue_ids` 与 `queue_skipped`，构建标记集合（只统计仍在队列中的 ID）；
  - 过滤 `ids` 保留未标记条目；`dryRun` 只打印预览；
  - 写回 `queue_ids`（`saveQueueIDs`）并把 `queue_skipped` 写为空字符串；
  - 打印 `Removed N skipped tracks from the queue`。
- 与 `--queue-skip-playlist` / `--queue-unskip-search` 同一风格，无新依赖；
  shell 补全自动包含新旗标（遍历 `flag.FlagSet`）。

## 文档职责

行为契约写入 `openspec/specs/playback-queue/spec.md` 与
`openspec/specs/keybinding-system/spec.md`；用户说明在 README 特性行与 CLI 表；
变更记录写入 CHANGELOG `[Unreleased]`。
