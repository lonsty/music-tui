## ADDED Requirements

### Requirement: 会话摘要恢复设置默认值

会话摘要中缺失的主题设置 SHALL 按 `mocha` 报告；缺失的图标集设置 SHALL 按
默认图标集报告；缺失的队列跳过设置按 0 报告。

#### Scenario: 默认值
- **WHEN** 全新数据库运行 `--session-json`
- **THEN** `queue_skipped` 为 0、`theme` 为 `mocha`、`icon_set` 为非空默认值
