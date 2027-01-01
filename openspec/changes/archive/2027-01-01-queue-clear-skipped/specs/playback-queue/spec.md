## ADDED Requirements

### Requirement: 清除全部队列跳过标记

队列浮层中按 `U`（`queue.clear_skipped`）SHALL 清除队列中全部跳过标记并
持久化（`queue_skipped` 清空），状态栏提示清除数量；没有任何跳过标记时 MUST
不做改动并提示 `没有需要清除的跳过标记`；该操作 SHALL 记录可 `u` 撤销的
快照（5 秒内恢复原有跳过标记）。

#### Scenario: 清除全部跳过标记
- **WHEN** 队列中有 2 个被标记跳过的条目时按 `U`
- **THEN** 所有跳过标记被清除并提示已清除 2 条，5 秒内按 `u` 可恢复

#### Scenario: 无跳过标记时按 U
- **WHEN** 队列中没有任何跳过标记时按 `U`
- **THEN** 队列与撤销快照保持不变并显示提示
