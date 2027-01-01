## ADDED Requirements

### Requirement: 可配置快进快退步长

`<` / `>`（`playback.seek_back` / `playback.seek_forward`）跳转的时长 SHALL
由设置 `seek_step`（秒，默认 5）决定，支持预设 1 / 5 / 10 / 15 / 30 / 60 秒；
设置面板 `Seek step` 字段按此顺序循环切换并持久化，切换后状态栏 SHALL 显示
本地化提示（如 `Seek step: 15s`）；缺失或非法值 MUST 回退为 5 秒。

#### Scenario: 默认步长
- **WHEN** 未设置 `seek_step` 时按 `>`
- **THEN** 播放位置前进 5 秒

#### Scenario: 切换步长
- **WHEN** 用户在设置面板把 Seek step 从 5s 切到 10s 后按 `<`
- **THEN** 状态栏显示 `Seek step: 10s` 且播放位置后退 10 秒
