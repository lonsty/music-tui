## ADDED Requirements

### Requirement: 播放输出应用 ReplayGain 增益

播放器 SHALL 支持一个默认 0 的播放增益（dB），并在播放输出音量上叠加：有效输出 = 音量旋钮对应的 dB + 播放增益（播放增益截断到 ±15 dB）。`off` 模式播放增益恒为 0；`track` 模式使用当前曲目的曲目增益；`album` 模式使用当前曲目的专辑增益（缺失时为 0）。播放、会话恢复与 8-bit 淡入淡出切换 SHALL 应用当前曲目对应的增益；播放中切换模式 SHALL 立即作用到当前输出；静音（音量为 0）时 SHALL 保持静默；音量旋钮与百分比显示语义不变。

#### Scenario: 曲目模式叠加曲目增益

- **WHEN** ReplayGain 模式为 `track`，当前曲目曲目增益为 -6 dB，用户音量为 1.0
- **THEN** 播放器的播放增益为 -6 dB，输出为 −3 dB + (−6 dB)

#### Scenario: 专辑模式使用专辑增益

- **WHEN** ReplayGain 模式为 `album`，当前曲目曲目增益为 -9 dB、专辑增益为 -2 dB
- **THEN** 播放增益为 -2 dB
- **AND** 曲目缺少专辑增益时播放增益为 0

#### Scenario: 增益截断与静音

- **WHEN** 曲目增益为 +40 dB 或静音状态下应用增益
- **THEN** 播放增益截断为 +15 dB
- **AND** 静音时输出保持静默

#### Scenario: 关闭模式不改变输出

- **WHEN** ReplayGain 模式为 `off`
- **THEN** 任意曲目的播放增益为 0，输出与未引入 ReplayGain 时一致
