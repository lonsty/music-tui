## ADDED Requirements

### Requirement: 队列移除跳过条目键位

键位注册表 SHALL 在队列浮层作用域把 `queue.remove_skipped` 绑定到 `Y`，帮助浮层与 README 生成快捷键表 SHALL 列出该绑定及其功能描述（移除队列中已标记跳过的条目）。

#### Scenario: 队列浮层 Y 解析为移除跳过条目

- **WHEN** 队列浮层打开时按下 `Y`
- **THEN** 按键解析为 `queue.remove_skipped` 并移除队列中的跳过条目

#### Scenario: 帮助列出该键位

- **WHEN** 用户打开帮助浮层
- **THEN** 队列分区包含 `Y` 与移除跳过条目的说明
