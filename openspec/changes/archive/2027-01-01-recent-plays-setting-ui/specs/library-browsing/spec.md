## ADDED Requirements

### Requirement: 曲目信息遵循设置面板最近播放条数

曲目信息浮层（`i`）加载最近播放记录时 SHALL 使用设置面板的最近播放条数
（启动时从 `recent_plays_limit` 恢复，切换时即时生效）。

#### Scenario: 切换后立即生效
- **WHEN** 用户把 Recent plays 设为 15 后打开一首播放 20 次曲目的曲目信息
- **THEN** 最近播放记录最多显示 15 条
