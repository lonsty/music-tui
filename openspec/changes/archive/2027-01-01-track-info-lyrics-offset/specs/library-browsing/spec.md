## ADDED Requirements

### Requirement: 曲目信息展示歌词偏移

曲目信息浮层（`i`）SHALL 在该曲目已保存非零歌词偏移时显示
`Lyrics offset` / `歌词偏移` 行（格式 `+0.5s` / `-1.0s`），未保存或为 0 时
MUST 省略该行且不改变既有字段顺序与滚动行为。

#### Scenario: 显示非零偏移
- **WHEN** 曲目已保存 500 毫秒歌词偏移并打开曲目信息浮层
- **THEN** 浮层显示 `Lyrics offset` 行与 `+0.5s`

#### Scenario: 无偏移省略
- **WHEN** 曲目未保存歌词偏移
- **THEN** 浮层不显示 `Lyrics offset` 行
