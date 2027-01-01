## ADDED Requirements

### Requirement: 曲目信息包含 ReplayGain 字段

`--track-info` SHALL 在 `Audio` 行之后于曲目存在非零 ReplayGain 增益时输出 `Replay gain: <曲目增益> dB / <专辑增益> dB` 行（仅一侧非零时只显示该侧，数值保留至多两位小数），两个增益均为 0 时 SHALL NOT 输出该行；`--track-info-json` SHALL 始终包含数值字段 `replay_gain_db` 与 `replay_album_gain_db`（未打标签为 0）。

#### Scenario: 文本输出增益行

- **WHEN** 曲目曲目增益为 -6.5、专辑增益为 -5 时运行 `--track-info`
- **THEN** 输出包含 `Replay gain: -6.5 dB / -5 dB`

#### Scenario: 无标签省略行

- **WHEN** 曲目两个增益均为 0 时运行 `--track-info`
- **THEN** 输出不含 `Replay gain` 行

#### Scenario: JSON 输出增益字段

- **WHEN** 曲目曲目增益为 1.25、专辑增益为 0 时运行 `--track-info-json`
- **THEN** JSON 对象含 `"replay_gain_db": 1.25` 与 `"replay_album_gain_db": 0`
