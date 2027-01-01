## ADDED Requirements

### Requirement: 设置面板收听排行条数字段

设置面板界面分组 SHALL 包含 `收听排行条数`（英文 `Listening top list`）字段：激活时在 5 / 10 / 20 / 50 预设之间循环、写回设置键 `listening_stats_top_limit` 并立即作用于收听统计浮层的排行上限，状态栏显示带新取值的本地化瞬态提示；设置搜索按本地化标签与当前数值文本匹配该字段。

#### Scenario: 切换收听排行条数

- **WHEN** 用户在设置面板选中 `收听排行条数` 字段并确认
- **THEN** 取值从 5 循环到 10，设置键 `listening_stats_top_limit` 为 `10`，状态栏显示新取值

#### Scenario: 搜索找到该字段

- **WHEN** 用户在设置搜索输入 `top list`
- **THEN** 设置面板只保留 `收听排行条数` 字段
