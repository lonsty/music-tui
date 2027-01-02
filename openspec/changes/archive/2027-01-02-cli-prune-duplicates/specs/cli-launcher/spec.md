## ADDED Requirements

### Requirement: 清理重复副本命令行

命令行 SHALL 支持一次性模式 `--prune-duplicates`：打开本地数据库后按与 `--duplicate-report` 相同的重复身份对曲库分组，对每个组保留最佳格式成员（质量同者取先出现者），删除其余副本的曲目行并清理其歌单行、播放历史、累计统计、播放日志、续播位置与歌词偏移引用，打印 `Removed N duplicate tracks` 并退出 0；不删除磁盘音频文件。组合 `--query <查询>`、`--sort-by identity|count|quality`（及 `--sort-desc`）与 `--limit <N>` 时，仅对过滤、排序并按组数截断后显示的组执行清理。该模式与其他一次性模式互斥（退出码 2）；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 清理重复副本

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本（另有若干不重复曲目），用户运行 `music-tui --prune-duplicates`
- **THEN** 删除 MP3 副本的曲目行及其歌单、历史、统计、播放日志、续播位置与歌词偏移引用，保留 FLAC 与不重复曲目，打印 `Removed 1 duplicate tracks` 并退出 0
- **WHEN** 再次运行 `music-tui --prune-duplicates`
- **THEN** 打印 `Removed 0 duplicate tracks` 并退出 0

#### Scenario: 按查询与数量限制清理

- **WHEN** 曲库有两个重复组，用户运行 `music-tui --prune-duplicates --query "s:X" --limit 1`
- **THEN** 只清理匹配查询且排序截断后显示的那一组副本，其余组保持 2 个及以上成员

#### Scenario: 试运行

- **WHEN** 用户运行 `music-tui --prune-duplicates --dry-run`
- **THEN** 只打印 `Would remove N duplicate tracks` 并退出 0，曲库、引用与队列均不改变

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--prune-duplicates` 与 `--stats` 或 `--duplicate-report`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理重复副本同步持久化队列

`--prune-duplicates` 删除副本后 SHALL 从持久化播放队列 `queue_ids` 中剔除被删副本的 ID 并保持其余条目顺序，同时移除 `queue_skipped` 中指向被删 ID 的跳过标记；删除失败或 `--dry-run` 时 MUST NOT 修改队列设置。

#### Scenario: 队列与跳过标记同步清理

- **WHEN** 队列为 `[best, copy, other]` 且 `copy` 与 `other` 均被标记跳过，用户运行 `music-tui --prune-duplicates`
- **THEN** `queue_ids` 变为 `[best, other]`，`queue_skipped` 只保留 `other`

#### Scenario: 试运行不改队列

- **WHEN** 队列含一个将被清理的副本，用户运行 `music-tui --prune-duplicates --dry-run`
- **THEN** `queue_ids` 与 `queue_skipped` 保持不变
