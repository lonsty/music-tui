## ADDED Requirements

### Requirement: 队列隐藏跳过条目与反转清除跳过

队列浮层 SHALL 提供动作 `queue.toggle_hide_skipped`（`M`）在显示全部条目与
隐藏被标记跳过的条目之间切换：隐藏态只显示未跳过条目（可与搜索过滤叠加），
状态栏提示 `Hiding skipped (N hidden)` / `Showing skipped`；没有跳过条目时
保持原样并提示 `No skipped entries to hide`。队列翻转 `queue.reverse`（`V`）
SHALL 清除全部跳过标记并持久化，`u` 撤销反转时 MUST 恢复原有顺序与跳过标记。
系统 MUST 按上述规则执行。

#### Scenario: 隐藏跳过条目
- **WHEN** 队列 3 条中 1 条标记跳过时按 `M`
- **THEN** 浮层只显示 2 条未跳过条目并提示隐藏数量，再按 `M` 恢复全部

#### Scenario: 反转清除并撤销恢复跳过标记
- **WHEN** 队列 [a, b, c] 中 b 标记跳过时按 `V` 后 5 秒内按 `u`
- **THEN** 反转后跳过标记清空，撤销后顺序与 b 的跳过标记恢复
