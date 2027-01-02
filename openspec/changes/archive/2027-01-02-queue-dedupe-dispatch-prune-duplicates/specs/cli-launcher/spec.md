## ADDED Requirements

### Requirement: 队列按重复身份清理副本命令行

命令行 SHALL 支持一次性模式 `--queue-prune-duplicates`：打开本地数据库后读取持久化队列 `queue_ids`，把其中仍在曲库的条目按与重复曲目报告相同的歌曲身份（小写显示艺术家、专辑、标题）分组；对成员数大于等于 2 的组保留音质最高的条目（同音质取队列中最先出现者），移除该组其余条目并写回 `queue_ids`；不在曲库的悬空 ID 与不重复条目保持原有相对顺序与位置。被移除 ID 在 `queue_skipped` 中的跳过标记 SHALL 同步移除（其余标记保持顺序）。无重复时队列与跳过标记不变并打印 `Removed 0 duplicate tracks from the queue`；有移除时打印 `Removed N duplicate tracks from the queue` 并退出 0。该模式与其他一次性模式互斥（退出码 2）；SHALL NOT 启动 TUI。

#### Scenario: 保留最佳格式条目并移除副本

- **WHEN** 持久化队列为同一歌曲的 MP3 与 FLAC 两个条目、另有一首不重复曲目和一个悬空 ID，用户运行 `music-tui --queue-prune-duplicates`
- **THEN** 队列移除 MP3 条目、保留 FLAC 条目，不重复曲目与悬空 ID 保持原位置，打印 `Removed 1 duplicate tracks from the queue` 并退出 0

#### Scenario: 同步清理跳过标记

- **WHEN** 队列为 `[flac, mp3, solo]` 且 `mp3` 与 `solo` 均标记跳过，用户运行 `music-tui --queue-prune-duplicates`
- **THEN** `queue_ids` 变为 `[flac, solo]`，`queue_skipped` 只保留 `solo`

#### Scenario: 试运行与无重复

- **WHEN** 用户运行 `music-tui --queue-prune-duplicates --dry-run`
- **THEN** 只打印 `Would remove N duplicate tracks from the queue` 并退出 0，`queue_ids` 与 `queue_skipped` 不变
- **WHEN** 队列没有同一身份的多条目时运行 `--queue-prune-duplicates`
- **THEN** 打印 `Removed 0 duplicate tracks from the queue` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-prune-duplicates` 与 `--queue-tracks` 或 `--dedupe-queue`
- **THEN** 以 2 退出并输出可读错误

## MODIFIED Requirements

### Requirement: 队列去重命令行

命令行 SHALL 支持 `--dedupe-queue`：打开本地数据库后移除持久化队列中重复的曲目 ID，每首曲目保留首次出现的位置与顺序（悬空 ID 同样按首次保留），打印 `Removed N duplicate tracks from the queue` 并以 0 退出（无重复时 N 为 0 且队列不变）；`--dry-run` 打印 `Would remove N duplicate tracks from the queue` 且不写入。该模式 SHALL 由主程序作为一次性模式分发执行并退出，SHALL NOT 启动 TUI；与其他一次性模式互斥（退出码 2）。

#### Scenario: 去除重复队列条目

- **WHEN** 持久化队列为 a、b、a、c、b，用户运行 `music-tui --dedupe-queue`
- **THEN** 队列变为 a、b、c 并打印 `Removed 2 duplicate tracks from the queue` 且退出 0

#### Scenario: 无重复与干跑

- **WHEN** 队列为 a、ghost、a 且用户运行 `--dedupe-queue --dry-run`
- **THEN** 打印 `Would remove 1 duplicate tracks from the queue`，队列仍为 a、ghost、a

#### Scenario: 互斥

- **WHEN** 用户同时传入 `--dedupe-queue` 与 `--clear-queue` 或其他一次性模式
- **THEN** 以 2 退出并输出可读错误
