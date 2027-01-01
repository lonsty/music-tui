## ADDED Requirements

### Requirement: 统计与会话信息中的完成度与续播数

`--stats` 在 `Total duration:` 之后输出 `Completion: <pct>%`（已播放过至少
一次曲目的总时长占曲库总时长的百分比，保留一位小数，空库或无时长时为
`0.0%`），在 `Rating distribution:` 之后输出 `Resume positions: <N>`（曲库内
仍有保存续播位置的曲目数）；`--stats-json` 增加 `listened_duration_ms`、
`completion_percent` 与 `resume_positions`。`--session` 输出
`Resume positions: <N>`，`--session-json` 增加 `resume_positions`。系统 MUST
按上述规则执行。

#### Scenario: 统计完成度
- **WHEN** 曲库两首各 100 秒的曲目中有一首播放过
- **THEN** `--stats` 输出 `Completion: 50.0%`，JSON 中 `completion_percent` 为 50

#### Scenario: 续播数统计
- **WHEN** 曲库中两首曲目保存了续播位置
- **THEN** `--stats` 输出 `Resume positions: 2`，`--session-json` 的 `resume_positions` 为 2
