## ADDED Requirements

### Requirement: CLI 按歌单或搜索批量跳过队列曲目

CLI SHALL 提供可重复的 `--queue-skip-playlist <歌单名>` 与
`--queue-skip-search <查询>` 旗标，把目标歌单的曲目或按共享搜索语义在曲库中
命中的曲目里仍在持久化队列的条目标记为跳过（写入 `queue_skipped`，按队列
顺序输出）；未知歌单 MUST 以退出码 1 退出，空名称或空白查询 MUST 以退出码 2
退出；两个旗标可与 `--queue-skip` / `--queue-unskip` 任意组合为同一次操作
（脚本先跳过再取消跳过，同一曲目同时命中时以取消跳过为准），命中但未入队的
曲目忽略；输出 `Skipped N queued tracks` / `Unskipped N queued tracks` 各一次
（仅打印出现的旗标对应行，`N` 只计状态实际变化的条目），`--dry-run` MUST
只打印 `Would skip N queued tracks` / `Would unskip N queued tracks` 且不写库；
与其他一次性模式组合时 MUST 以退出码 2 退出。

#### Scenario: 按歌单跳过
- **WHEN** 队列包含歌单 Road 中的曲目 A 与曲目 B，运行 `--queue-skip-playlist Road`
- **THEN** 打印 `Skipped 2 queued tracks` 且 `--queue-json` 中 A、B 的 `skipped` 为 true

#### Scenario: 按搜索跳过并与取消跳过组合
- **WHEN** 队列包含 Alpha、Beta，运行 `--queue-skip-search alpha --queue-unskip <Alpha 路径>`
- **THEN** 打印 `Skipped 1 queued tracks` 与 `Unskipped 1 queued tracks`，最终 Alpha 未跳过而其他命中曲目被跳过

#### Scenario: 未知歌单与空值
- **WHEN** 运行 `--queue-skip-playlist Missing` 或 `--queue-skip-search "   "`
- **THEN** 分别以退出码 1 与 2 退出且不修改 `queue_skipped`

#### Scenario: 预览模式
- **WHEN** 运行 `--queue-skip-search alpha --dry-run`
- **THEN** 打印 `Would skip 1 queued tracks` 且 `queue_skipped` 保持不变
