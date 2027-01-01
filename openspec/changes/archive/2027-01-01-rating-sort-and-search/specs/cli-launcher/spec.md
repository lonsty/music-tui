## ADDED Requirements

### Requirement: 历史与最常播放命令行评分排序字段

`--sort-by-field` SHALL 额外接受字段 `rating` 用于 `--history`、`--history-json`、`--top-played` 与 `--top-played-json`：已评分曲目按评分从高到低稳定排列，未评分曲目排在最后；配合 `--sort-desc` 时已评分曲目按评分从低到高排列、未评分曲目仍排在最后。帮助文本与 `--completion` 的 `sort-by-field` 候选 SHALL 列出 `rating`。

#### Scenario: 最近播放按评分排序

- **WHEN** 历史含 4 星的 A、2 星的 B 与未评分的 C，用户运行 `music-tui --history --sort-by-field rating`
- **THEN** 输出顺序为 A、B、C

#### Scenario: 最常播放按评分倒序

- **WHEN** 统计含 4 星的 A 与 2 星的 B 及未评分的 C，用户运行 `music-tui --top-played --sort-by-field rating --sort-desc`
- **THEN** 输出顺序为 B、A、C
