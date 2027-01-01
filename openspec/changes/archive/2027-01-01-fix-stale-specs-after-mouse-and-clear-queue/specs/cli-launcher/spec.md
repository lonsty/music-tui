## ADDED Requirements

### Requirement: CLI 清空队列并清除跳过标记

`--clear-queue` SHALL 清空持久化播放队列（`queue_ids` 写为空数组）并同时清空
`queue_skipped` 跳过标记，打印 `Cleared N queued tracks`（`--dry-run` 只打印
`Would clear N queued tracks`）；不得遗留过期跳过标记。`--clear-queue-skipped`
SHALL 只清除持久化队列的全部跳过标记（`queue_ids` 不变），打印
`Cleared N skip markers`（`--dry-run` 只打印 `Would clear N skip markers`）；
两者与其他一次性模式组合时 MUST 以退出码 2 退出。系统 MUST 按上述规则执行。

#### Scenario: 清空队列清除标记
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过时运行 `--clear-queue`
- **THEN** 打印 `Cleared 2 queued tracks`，`queue_ids` 为 `[]` 且 `queue_skipped` 为空

#### Scenario: 只清除跳过标记
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过时运行 `--clear-queue-skipped`
- **THEN** 打印 `Cleared 1 skip markers`，`queue_skipped` 为空且 `queue_ids` 仍为 `[A, B]`
