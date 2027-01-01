## ADDED Requirements

### Requirement: 均衡器预设设置持久化

`eq_preset` 设置键随会话保存并在启动时由全局偏好加载恢复，在设置面板切换
时立即写入；未知值按平坦处理。系统 MUST 按上述规则执行。

#### Scenario: 退出保存预设
- **WHEN** 当前预设为「人声」时退出
- **THEN** `eq_preset` 保存为 `vocal`，下次启动恢复人声预设
