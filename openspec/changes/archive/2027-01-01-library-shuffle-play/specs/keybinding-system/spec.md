## ADDED Requirements

### Requirement: 本地曲库随机播放键位

键位注册表 SHALL 在本地曲库曲目列表作用域把 `library.shuffle_play` 绑定到 `S`，帮助浮层与 README 生成键位表 SHALL 列出该绑定；歌单列表层、分组视图、歌单曲目层与队列浮层的 `S` SHALL 继续解析为各自的洗牌 / 随机重排动作，不解析为 `library.shuffle_play`。

#### Scenario: 本地曲库解析 S

- **WHEN** 本地曲库曲目列表用户按 `S`
- **THEN** 解析为 `library.shuffle_play`

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在歌单列表层、分组视图、歌单曲目层或队列浮层按 `S`
- **THEN** 分别解析为 `playlist.shuffle_play`、`library.shuffle_play_group`、`playlist.shuffle` 或 `queue.shuffle`
