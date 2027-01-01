## ADDED Requirements

### Requirement: 会话摘要包含歌词偏移步长

`--session` SHALL 在 `Recent plays limit: <N>` 之后输出 `Lyrics offset step: <N>ms`（`lyrics_offset_step` 缺失、非法按 500ms，越界夹紧 50..5000ms）；`--session-json` SHALL 增加整数 `lyrics_offset_step_ms`（同样规则）。`--session` 与 `--session-json` 仍为只读模式，不修改数据。

#### Scenario: 默认步长

- **WHEN** 全新数据库运行 `--session` 与 `--session-json`
- **THEN** 文本输出包含 `Lyrics offset step: 500ms`，JSON 的 `lyrics_offset_step_ms` 为 500

#### Scenario: 已保存步长

- **WHEN** 设置 `lyrics_offset_step` 为 `1000` 时运行 `--session-json`
- **THEN** `lyrics_offset_step_ms` 为 1000
