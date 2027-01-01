## ADDED Requirements

### Requirement: 设置面板播放速度字段

设置面板 SHALL 在最近播放条数字段之后提供 `Speed` / `倍速` 字段：按
`Enter` 在 0.5x / 0.8x / 1.0x / 1.2x / 1.5x / 2.0x 预设间循环（当前值不在
预设中时回到 0.5x），立即作用于播放器、持久化到 `playback_speed` 并在状态栏
显示速度提示；重启后恢复。系统 MUST 按上述规则执行。

#### Scenario: 循环预设并持久化
- **WHEN** 用户在设置面板把 Speed 从 1.0x 切到 1.2x 后退出并重新启动
- **THEN** 启动后播放速度为 1.2x 且状态栏倍速徽章显示 ` 1.2x `
