## ADDED Requirements

### Requirement: 曲目 JSON 输出统一包含评分

命令行所有曲目级 JSON 输出 SHALL 在每个曲目对象中包含整数 `rating` 字段（0–5，未评分为 0，越界值按 0–5 截断），且 SHALL NOT 移除或重命名既有字段：`--search-json`、`--list-tracks-json`、`--playlist-tracks-json`、`--list-favorites-json`、`--playlist-diff-json`、`--queue-json`（仅存在于曲库的条目）、`--history-json`、`--top-played-json`、`--missing-files-json`、`--duplicate-report-json`（每个成员）、`--play-log-json` 与 `--session-json`（`last_track`）。`--queue-json` 的缺失条目（仅 `id` 与 `missing`）与 `--session-json` 缺失曲目时的 `last_track: null` 保持不变；文本输出与 M3U/CSV 导出 SHALL NOT 变化。

#### Scenario: 搜索与曲库列表 JSON 输出评分

- **WHEN** 曲库中曲目 A 评分为 4、曲目 B 未评分，用户运行 `music-tui --search-json ""` 或 `--list-tracks-json`
- **THEN** 输出数组中 A 的对象含 `"rating":4`，B 的对象含 `"rating":0`

#### Scenario: 歌单与队列 JSON 输出评分

- **WHEN** 歌单 Road 含评分为 3 的曲目且队列含该曲目与一个已删除曲目 ID，用户运行 `music-tui --playlist-tracks-json Road` 与 `--queue-json`
- **THEN** 歌单曲目对象与队列中该曲目的对象含 `"rating":3`，队列中缺失条目仍只含 `id` 与 `missing`

#### Scenario: 历史、统计与重复报告 JSON 输出评分

- **WHEN** 评分为 5 的曲目有播放记录且存在重复组，用户运行 `--history-json`、`--top-played-json`、`--play-log-json`、`--duplicate-report-json` 或 `--session-json`
- **THEN** 对应曲目对象（含重复组成员与 `last_track`）均含 `"rating":5`
