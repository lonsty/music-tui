## ADDED Requirements

### Requirement: 歌单列表去重键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.list_dedupe_all` 绑定到 `D`；其他作用域 SHALL NOT 把 `D` 解析为该动作（歌单曲目层与队列浮层的 `D` 分别仍为 `playlist.dedupe` 与 `queue.dedupe`）；帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 帮助与 README 列出歌单列表去重键位

- **WHEN** 用户查看歌单列表键位表
- **THEN** 可见 `D` 对应全部歌单去重
