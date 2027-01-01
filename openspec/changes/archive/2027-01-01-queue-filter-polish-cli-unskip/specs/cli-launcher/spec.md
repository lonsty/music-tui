## ADDED Requirements

### Requirement: CLI 按歌单或搜索批量取消跳过队列曲目

CLI SHALL 提供可重复的 `--queue-unskip-playlist <歌单名>` 与 `--queue-unskip-search <查询>` 旗标，清除目标歌单曲目或共享搜索命中曲目中仍在持久化队列的条目的跳过标记并写回 `queue_skipped`。未知歌单 MUST 以退出码 1 退出且不写库，空名称或空白查询 MUST 以退出码 2 退出；与其他一次性模式组合时 MUST 以退出码 2 退出；命中但未入队的曲目忽略。

#### Scenario: 按歌单取消跳过

- **WHEN** 队列包含歌单 Road 中的曲目 A 与曲目 B 且二者均被标记跳过，运行 `--queue-unskip-playlist Road`
- **THEN** 打印 `Unskipped 2 queued tracks` 且 `--queue-json` 中 A、B 的 `skipped` 为 false

#### Scenario: 未知歌单与空值

- **WHEN** 运行 `--queue-unskip-playlist Missing` 或 `--queue-unskip-search "   "`
- **THEN** 分别以退出码 1 与 2 退出且不修改 `queue_skipped`

### Requirement: CLI 取消跳过与跳过旗标组合

批量取消跳过旗标 SHALL 可与 `--queue-skip`、`--queue-skip-playlist`、`--queue-skip-search` 与 `--queue-unskip` 组合为同一次操作：先执行全部跳过再执行全部取消跳过，同一曲目同时命中时以取消跳过为准。输出 `Skipped N queued tracks` 与 `Unskipped N queued tracks`（仅打印出现旗标对应的行，`N` 只计状态实际变化的条目）；`--dry-run` MUST 只打印 `Would skip N queued tracks` / `Would unskip N queued tracks` 且不写库。

#### Scenario: 按搜索取消跳过并与跳过组合

- **WHEN** 队列包含 Alpha、Beta 且均被标记跳过，运行 `--queue-skip-search beta --queue-unskip-search alpha`
- **THEN** 打印 `Skipped 1 queued tracks` 与 `Unskipped 1 queued tracks`，最终 Alpha 未跳过而 Beta 被跳过

#### Scenario: 预览模式

- **WHEN** 运行 `--queue-unskip-search alpha --dry-run`
- **THEN** 打印 `Would unskip 1 queued tracks` 且 `queue_skipped` 保持不变
