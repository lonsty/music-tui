## ADDED Requirements

### Requirement: CLI 排除队列跳过条目

CLI SHALL 提供 `--exclude-skipped` 修饰旗标：与 `--export-queue`、
`--save-queue-playlist`、`--queue-tracks`、`--queue-json` 任一模式同用时，
在输出或保存歌单前排除仍被 `queue_skipped` 标记跳过的条目，其余条目顺序与
缺失条目处理 MUST 保持不变；未配合上述模式时 MUST 以退出码 2 退出。

#### Scenario: 导出排除跳过条目
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过并运行 `--export-queue out.m3u --exclude-skipped`
- **THEN** 导出的 M3U 仅包含 A
