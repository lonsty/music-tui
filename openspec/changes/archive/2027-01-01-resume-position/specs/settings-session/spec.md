## ADDED Requirements

### Requirement: 续播记忆设置

设置面板在 ReplayGain 之后提供 `Resume memory`（续播记忆）字段，在开 / 关
之间循环，立即持久化到 `resume_memory`，启动时恢复（缺失或未知值视为开），
退出时保存。系统 MUST 按上述规则执行。

#### Scenario: 循环切换并持久化
- **WHEN** 用户在设置面板对续播记忆字段按 Enter
- **THEN** 开关切换，写入 `resume_memory` 并显示状态提示

#### Scenario: 启动恢复与回退
- **WHEN** 启动时 `resume_memory` 为 `off`
- **THEN** 续播记忆为关闭；缺失或非法值视为开启
