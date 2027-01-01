## ADDED Requirements

### Requirement: ReplayGain 模式设置

设置面板 SHALL 在在线歌词字段之后新增「ReplayGain」字段，确认动作按 Off、Track、Album 的顺序循环切换并立即持久化设置键 `replay_gain_mode`（值 `off`、`track`、`album`，缺失或未知值回退 `off`）；浏览态显示当前模式名称，切换后状态栏显示本地化瞬态提示并把新增益立即应用到正在播放曲目；应用启动 SHALL 恢复已保存模式，退出会话 SHALL 保存当前模式。

#### Scenario: 循环切换模式

- **WHEN** 用户在 ReplayGain 字段连续触发确认动作四次
- **THEN** 模式依次变为 Track、Album、Off 与 Track 并持久化到设置键
- **AND** 状态栏显示新模式的本地化瞬态提示

#### Scenario: 启动恢复与回退

- **WHEN** 设置中 `replay_gain_mode` 为 `album` 时启动应用
- **THEN** ReplayGain 模式为 `album`
- **WHEN** 设置中 `replay_gain_mode` 为未知值
- **THEN** 模式回退为 `off`
