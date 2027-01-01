## ADDED Requirements

### Requirement: 曲目信息浮层显示 ReplayGain 与续播位置

曲目信息浮层（`i`）在音频属性行之后，若曲目 ReplayGain（曲目或专辑增益任一
非零）存在则显示 `ReplayGain` 行（`<track> dB / <album> dB`，为零的一侧
省略），若该曲目保存了续播位置则显示 `Resume at` 行（`m:ss` 或 `h:mm:ss`）；
不存在时不显示对应行。系统 MUST 按上述规则执行。

#### Scenario: 已标记 ReplayGain 的曲目
- **WHEN** 打开 `ReplayGain` 为 -6.5 dB、专辑 -5 dB 的曲目信息浮层
- **THEN** 音频属性下方显示 `ReplayGain  -6.5 dB / -5 dB`

#### Scenario: 无标签无续播不显示
- **WHEN** 曲目无 ReplayGain 标签且无保存续播位置
- **THEN** 浮层不显示 `ReplayGain` 与 `Resume at` 行
