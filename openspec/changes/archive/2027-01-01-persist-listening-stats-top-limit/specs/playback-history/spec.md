## ADDED Requirements

### Requirement: 收听统计排行条数设置

收听统计浮层（`8`）与收听排行相关导出 SHALL 使用可配置的排行条数上限（Top tracks、Top artists、Top albums 与 Top genres 各自最多保留的条目数）：默认 5，持久化到设置键 `listening_stats_top_limit`（取值夹紧到 1..50，缺失或非法值回退 5），启动时恢复；设置浮层字段 `Top list` 在 5 / 10 / 20 / 50 之间循环并写回该键。改变上限后浮层重新聚合，可选中行数、滚动总行数、点击命中行与 `Enter`/`e`/`E`/`w`/`W`/`s`/`x` 等排行操作均按新上限生效；`--listening-stats[-json]` 与文本输出的排行同样遵循该上限。默认值 5 时行为与既有规格一致。

#### Scenario: 设置浮层切换排行条数并持久化

- **WHEN** 用户在设置浮层把 `收听排行条数` 字段从 5 切换到 10
- **THEN** 设置 `listening_stats_top_limit` 写为 `10`，重启后字段仍显示 10

#### Scenario: 浮层按新上限显示排行

- **WHEN** 播放日志覆盖 12 位不同艺术家且 `listening_stats_top_limit` 为 10，用户打开收听统计浮层
- **THEN** Top artists 区块显示 10 行并可选中，超过 10 位的艺术家不显示

#### Scenario: 非法值回退默认

- **WHEN** 设置 `listening_stats_top_limit` 为 `bogus` 或 `0` 或 `999`
- **THEN** 生效排行条数回退或夹紧（`bogus`/`0` 为 5，`999` 为 50）
