## ADDED Requirements

### Requirement: CLI 曲目信息歌词偏移字段

`--track-info` SHALL 在已保存非零歌词偏移时输出 `Lyrics offset: <±秒>s`
行；`--track-info-json` SHALL 始终包含整数 `lyrics_offset_ms`（毫秒，未设置
为 0）。

#### Scenario: JSON 包含偏移
- **WHEN** 曲目已保存 -1000 毫秒歌词偏移并运行 `--track-info-json`
- **THEN** JSON 中 `lyrics_offset_ms` 为 -1000 且文本输出包含 `Lyrics offset: -1.0s`
