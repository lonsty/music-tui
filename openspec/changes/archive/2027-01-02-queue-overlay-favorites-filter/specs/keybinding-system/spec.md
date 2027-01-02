## ADDED Requirements

### Requirement: 队列浮层仅收藏键位

键位注册表 SHALL 在队列浮层作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成快捷键表 SHALL 列出该绑定。其他作用域已有的 `F` 绑定保持不变。

#### Scenario: 队列浮层 F 解析为仅收藏

- **WHEN** 队列浮层打开时按下 `F`
- **THEN** 按键解析为 `library.only_favorites` 并切换队列浮层的仅收藏筛选
