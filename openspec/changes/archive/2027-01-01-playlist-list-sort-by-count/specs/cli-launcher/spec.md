## ADDED Requirements

### Requirement: 歌单列表按缺失曲目数排序

`--list-playlists[-json]` 与 `--sort-playlists` 的 `--sort-by` SHALL 额外接受
字段 `missing`：按缺失曲目数降序排序（相同缺失数保持原顺序），
`--sort-desc` 时反转结果；`--sort-playlists --sort-by missing` 持久化新顺序并
继续打印既有摘要行。帮助文本与补全候选 MUST 列出 `missing`。系统 MUST 按上述
规则执行。

#### Scenario: 按缺失曲目数排序
- **WHEN** 歌单 A 缺 2 首、歌单 B 缺 0 首，用户运行 `--list-playlists-json --sort-by missing`
- **THEN** A 排在 B 之前

#### Scenario: 持久化排序
- **WHEN** 歌单顺序为 Alpha（缺 1 首）、Beta（缺 0 首），用户运行 `--sort-playlists --sort-by missing`
- **THEN** 顺序变为 Alpha、Beta 并打印 `Sorted 2 playlists`
