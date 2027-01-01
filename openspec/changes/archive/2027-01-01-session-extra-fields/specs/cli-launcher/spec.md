## ADDED Requirements

### Requirement: 会话摘要包含队列跳过与外观设置

`--session` SHALL 在 `Queue: N tracks` 之后输出 `Queue skipped: N`（统计
`queue_skipped` 中仍在 `queue_ids` 内的条目数），并在 `Local view:` 之后输出
`Theme: <主题>` 与 `Icon set: <图标集>`；`--session-json` SHALL 增加
`queue_skipped`、`theme` 与 `icon_set` 字段。缺失设置时主题默认 `mocha`、
图标集使用默认图标集值。

#### Scenario: 显示跳过数与主题
- **WHEN** 队列中 1 条被标记跳过且主题设置为 `latte`
- **THEN** `--session` 输出 `Queue skipped: 1` 与 `Theme: latte`，JSON 中 `queue_skipped` 为 1 且 `theme` 为 `latte`
