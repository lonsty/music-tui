## ADDED Requirements

### Requirement: CLI 清除队列跳过标记

`--clear-queue-skipped` SHALL 清除持久化队列的全部跳过标记，把
`queue_skipped` 写为空并打印 `Cleared N skip markers`（N 为仍指向队列内条目的
标记数）；配合 `--dry-run` MUST 只打印 `Would clear N skip markers` 而不修改
数据；与其他模式组合时 MUST 退出 2。`--clear-queue` 清空队列时 SHALL 同时清空
`queue_skipped`，不遗留过期标记。系统 MUST 按上述规则执行。

#### Scenario: 清除全部跳过标记
- **WHEN** 队列有 3 条其中 2 条标记跳过时运行 `--clear-queue-skipped`
- **THEN** 打印 `Cleared 2 skip markers` 且 `queue_skipped` 为空，`queue_ids` 不变

#### Scenario: 清空队列同时清除跳过标记
- **WHEN** 队列存在跳过标记时运行 `--clear-queue`
- **THEN** `queue_ids` 变为 `[]` 且 `queue_skipped` 被清空
