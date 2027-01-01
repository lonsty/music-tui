## ADDED Requirements

### Requirement: 设置面板最近播放条数字段

设置面板 SHALL 在音量步长字段之后提供 `Recent plays` / `最近播放条数` 字段：
按 `Enter` 在 5 / 10 / 15 / 20 之间循环，立即生效并持久化到
`recent_plays_limit`，重启后恢复；切换时状态栏 SHALL 显示本地化提示
（如 `Recent plays: 10`）。

#### Scenario: 循环与持久化
- **WHEN** 用户在设置面板把 Recent plays 从 5 切到 10 后退出并重新启动
- **THEN** 启动后曲目信息浮层加载最近播放记录上限为 10 条
