## ADDED Requirements

### Requirement: 可配置音量步长

`+` / `=`、`-` 与媒体键音量增减（以及静音切换前的音量基准）SHALL 按设置
`volume_step`（默认 0.10）改变音量，预设 0.05 / 0.10 / 0.15 / 0.20 / 0.25；
设置面板 `Volume step` 字段按此顺序循环并持久化，切换后状态栏 SHALL 显示
本地化提示（如 `Volume step: 15%`）；缺失或非法值 MUST 回退为 0.10。

#### Scenario: 默认音量步长
- **WHEN** 未设置 `volume_step` 时从音量 1.0 按 `-`
- **THEN** 音量变为 0.9

#### Scenario: 切换音量步长
- **WHEN** 用户在设置面板把 Volume step 从 10% 切到 15% 后按 `-`
- **THEN** 状态栏显示 `Volume step: 15%` 且音量减少 0.15
