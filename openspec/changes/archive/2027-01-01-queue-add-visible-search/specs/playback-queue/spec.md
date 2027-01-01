## ADDED Requirements

### Requirement: 批量入队撤销

通过 `queue.append_visible` 追加多个曲目 SHALL 只拍一次快照并作为队列撤销快照（5 秒窗口）；快照与队列当前状态一致时按 `u`（`queue.undo_clear`）SHALL 一次性恢复入队前的完整队列顺序与游标。后续队列变更（出队、清空等）SHALL 使该快照失效（沿用既有撤销规则）。

#### Scenario: 撤销整批入队

- **WHEN** 队列为空时通过 `queue.append_visible` 追加 3 首，5 秒内打开队列浮层按 `u`
- **THEN** 队列恢复为空
