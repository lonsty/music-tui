## ADDED Requirements

### Requirement: 可见曲目整批入队键位

键位注册表 SHALL 在本地曲库曲目列表与歌单曲目层作用域把 `queue.append_visible` 绑定到 `A`，帮助浮层与 README 生成键位表 SHALL 列出该绑定；其他作用域 SHALL NOT 把 `A` 解析为 `queue.append_visible`。

#### Scenario: 曲目列表层解析 A

- **WHEN** 本地曲库或歌单曲目层用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在队列浮层或最近播放浮层按 `A`
- **THEN** 不解析为 `queue.append_visible`
