## ADDED Requirements

### Requirement: 设置面板音量步长字段

设置面板 SHALL 在快退快进步长字段之后提供 `Volume step` / `音量步长` 字段：
按 `Enter` 在 5% / 10% / 15% / 20% / 25% 之间循环，立即生效并持久化到
`volume_step`，重启后恢复。

#### Scenario: 持久化恢复
- **WHEN** 用户把 Volume step 设为 20% 后退出并重新启动
- **THEN** 启动后音量按键步长为 0.20
