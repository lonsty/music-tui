## ADDED Requirements

### Requirement: 队列移除跳过条目

队列浮层 SHALL 提供动作 `queue.remove_skipped`（`Y`）把队列中当前被标记跳过的条目全部移除：写回持久化队列 `queue_ids` 并清空 `queue_skipped`，刷新当前搜索 / 隐藏跳过过滤视图，游标尽量停留在操作前选中的条目上；操作 SHALL 纳入 5 秒 `queue.undo_clear` 撤销快照，按 `u` 恢复移除前的队列顺序与跳过标记，下次其他队列变更后旧快照失效；没有跳过条目时 SHALL 不改动队列、撤销快照与持久化值并显示本地化无操作提示。

#### Scenario: 移除跳过条目并撤销

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过时在队列浮层按 `Y`
- **THEN** 队列变为 `[a, c]` 并持久化，`queue_skipped` 清空，状态栏提示移除 1 条，5 秒内按 `u` 恢复为 `[a, b, c]` 且 `b` 重新标记跳过

#### Scenario: 无跳过条目时无操作

- **WHEN** 队列中没有任何跳过条目时按 `Y`
- **THEN** 队列顺序、持久化值与撤销快照均不改变，状态栏显示无操作提示

#### Scenario: 隐藏视图下移除后显示剩余条目

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过、隐藏跳过视图开启时按 `Y`
- **THEN** 队列变为 `[a, c]`，过滤视图显示 `a` 与 `c` 且标题不再显示隐藏计数芯片

### Requirement: CLI 移除跳过队列条目

CLI SHALL 提供 `--queue-remove-skipped` 模式：从持久化队列移除仍被 `queue_skipped` 标记的条目并把 `queue_skipped` 写为空字符串，打印 `Removed N skipped tracks from the queue`；配合 `--dry-run` MUST 只打印 `Would remove N skipped tracks from the queue` 且不写库；与其他一次性模式组合时 MUST 以退出码 2 退出。

#### Scenario: 移除持久化队列的跳过条目

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过时运行 `--queue-remove-skipped`
- **THEN** 打印 `Removed 1 skipped tracks from the queue`，`queue_ids` 变为 `["a","c"]` 且 `queue_skipped` 为空

#### Scenario: 预览模式

- **WHEN** 队列存在跳过条目时运行 `--queue-remove-skipped --dry-run`
- **THEN** 打印 `Would remove N skipped tracks from the queue` 且 `queue_ids` 与 `queue_skipped` 不变
