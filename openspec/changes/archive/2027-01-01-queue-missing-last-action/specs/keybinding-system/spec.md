## ADDED Requirements

### Requirement: 队列缺失条目移至末尾键位

键位注册表 SHALL 在队列浮层作用域把 `queue.missing_last` 绑定到 `m`，帮助浮层与 README 快捷键表 SHALL 列出该绑定及其功能描述（把缺失条目移至队列末尾）。

#### Scenario: 队列浮层 m 解析为缺失条目移至末尾

- **WHEN** 队列浮层打开时按下 `m`
- **THEN** 按键解析为 `queue.missing_last` 并执行缺失条目移至末尾

#### Scenario: 帮助列出该键位

- **WHEN** 用户打开帮助浮层
- **THEN** 队列分区包含 `m` 与缺失条目移至末尾的说明
