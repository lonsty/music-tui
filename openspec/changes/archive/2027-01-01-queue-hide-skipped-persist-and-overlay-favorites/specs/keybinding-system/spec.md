## ADDED Requirements

### Requirement: 浮层仅收藏键位

键位注册表 SHALL 在最近播放、最常播放、重复曲目与收听统计浮层作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库、分组与歌单曲目层级已有的 `F` 绑定保持不变。

#### Scenario: 浮层 F 解析为仅收藏

- **WHEN** 最近播放、最常播放、重复曲目或收听统计浮层打开时按下 `F`
- **THEN** 按键解析为 `library.only_favorites` 并切换该浮层的仅收藏筛选
