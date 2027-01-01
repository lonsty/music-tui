## ADDED Requirements

### Requirement: 设置面板快退快进步长字段

设置面板 SHALL 在均衡器字段之后提供 `Seek step` / `快退快进` 字段：按
`Enter` 在 1 / 5 / 10 / 15 / 30 / 60 秒之间循环，立即生效并持久化到
`seek_step`，重启后恢复。

#### Scenario: 持久化恢复
- **WHEN** 用户把 Seek step 设为 30s 后退出并重新启动
- **THEN** 启动后 `<` / `>` 步长为 30 秒
