## ADDED Requirements

### Requirement: 浮层另存为歌单键位

键位注册表 SHALL 把 ActionID `replay.save_playlist`、`top_played.save_playlist`、`duplicates.save_playlist` 与 `listening_stats.save_playlist` 分别绑定到物理键 `s`，作用于对应的最近播放、最常播放、重复曲目与收听统计浮层 scope，描述与提示文案中英文均需存在；队列浮层的 `s`（`queue.save_playlist`）保持不变。

#### Scenario: 按 s 解析为另存为歌单

- **WHEN** 用户在最近播放浮层按 `s`
- **THEN** 解析为 `replay.save_playlist`
- **WHEN** 用户在收听统计浮层按 `s`
- **THEN** 解析为 `listening_stats.save_playlist`

#### Scenario: 队列浮层不受影响

- **WHEN** 用户在队列浮层按 `s`
- **THEN** 仍解析为 `queue.save_playlist`
