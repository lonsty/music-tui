## ADDED Requirements

### Requirement: 曲库统计包含文件大小与评分分布

`--stats` 文本输出 SHALL 在 `Tracks: <N>` 之后包含 `Total size: <大小>`（文件大小合计，按 `library.FormatFileSize` 格式如 `1.5 GB`、`512 B`；合计不大于 0 时为空值 `Total size: `），并在 `Play log entries:` 之后包含 `Rated: <已评分数>/<曲目总数>` 与 `Rating distribution: 5★ <n>, 4★ <n>, 3★ <n>, 2★ <n>, 1★ <n>, 0★ <n>`（固定 5★ 到 0★ 六档，缺失档位为 0，空库全 0）。`--stats-json` SHALL 在既有字段之外包含整数 `rated`（评分大于 0 的曲目数）与对象 `rating_distribution`（键 `"0"` 到 `"5"` 全部存在并给出数量）。既有行与字段顺序 SHALL 保持不变。

#### Scenario: 文本统计包含大小与评分分布

- **WHEN** 曲库有 2 首曲目共 2 MiB，其中 1 首评 5 星、1 首评 2 星且第三首未评分不存在，用户运行 `music-tui --stats`
- **THEN** 输出含 `Total size: 2 MB`、`Rated: 2/2` 与 `Rating distribution: 5★ 1, 4★ 0, 3★ 0, 2★ 1, 1★ 0, 0★ 0`

#### Scenario: JSON 统计包含评分分布

- **WHEN** 同上状态用户运行 `music-tui --stats-json`
- **THEN** `rated` 为 2 且 `rating_distribution` 中 `"5"` 为 1、`"2"` 为 1、其余为 0

#### Scenario: 空库统计

- **WHEN** 曲库没有曲目且用户运行 `music-tui --stats`
- **THEN** 输出 `Total size: `（空值）、`Rated: 0/0` 与六档全 0 的评分分布

### Requirement: 收听统计包含收听曲目数

`--listening-stats` 文本输出 SHALL 在 `Total listening time:` 之后包含 `Tracks listened: <N>` 行：N 为当前 `--query` 与时间窗口下出现在播放日志中且仍存在于曲库的不同曲目数（空日志为 0）；`--listening-stats-json` SHALL 在既有字段之外包含整数 `tracks_listened`，取值规则相同。其余行与字段保持不变。

#### Scenario: 文本与 JSON 输出收听曲目数

- **WHEN** 播放日志含 3 条播放记录覆盖 2 首仍在曲库的曲目，用户运行 `music-tui --listening-stats`
- **THEN** 输出在 `Total listening time:` 之后包含 `Tracks listened: 2`
- **WHEN** 用户运行 `music-tui --listening-stats-json --query s:miles`
- **THEN** JSON 的 `tracks_listened` 为匹配且被播放过的曲目数

#### Scenario: 空日志

- **WHEN** 播放日志为空且用户运行 `music-tui --listening-stats`
- **THEN** 输出 `Tracks listened: 0`
