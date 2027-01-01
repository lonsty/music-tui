## ADDED Requirements

### Requirement: 会话摘要包含播放设置

`--session` SHALL 在音量行之后输出已保存的播放设置（缺失或非法值按默认值）：
`Speed: <两位小数>x`（默认 `1.00x`、截断 0.5–2.0）、`Seek step: <N>s`
（默认 5）、`Volume step: <两位小数>`（默认 0.10）与
`Recent plays limit: <N>`（默认 5）；`--session-json` MUST 增加对应数值字段
`speed`、`seek_step_ms`（毫秒）、`volume_step` 与 `recent_plays_limit`，
取值与 TUI 启动恢复一致。系统 MUST 按上述规则执行。

#### Scenario: 默认值
- **WHEN** 设置表没有相关键时运行 `--session`
- **THEN** 输出 `Speed: 1.00x`、`Seek step: 5s`、`Volume step: 0.10`、`Recent plays limit: 5`，JSON 字段为 1、5000、0.1、5

#### Scenario: 已保存设置
- **WHEN** `playback_speed=1.50`、`seek_step=15`、`volume_step=0.20`、`recent_plays_limit=10`
- **THEN** 摘要与 JSON 反映这些值，非法值回退默认
