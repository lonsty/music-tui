# CLI 清理重复副本（--prune-duplicates）

## Why

第 710 轮在 TUI 的重复曲目浮层中新增了 `X`（两次确认）移除当前显示各组的非最佳副本，但命令行只有只读报告（`--duplicate-report[-json]`）与导出（`--duplicate-report-m3u[-all]`），没有对应的清理模式。与 `--prune-missing` 配对 `--missing-files` 一样，自动化脚本与批量维护场景需要 `--prune-duplicates`：按同一重复身份与最佳格式规则移除重复副本并清理引用，且共享 `--query` / `--sort-by` / `--limit` 过滤范围，并支持 `--dry-run` 预览。

## What Changes

- 命令行新增一次性模式 `--prune-duplicates`：打开数据库后按 `library.DuplicateGroups` 身份分组，对每个组保留最佳格式成员（质量同者取先出现者），删除其余副本的曲目行及其孤儿引用（歌单行、播放历史、累计统计、播放日志、续播位置、歌词偏移设置），打印 `Removed N duplicate tracks` 并退出 0；无重复打印 `Removed 0 duplicate tracks` 且数据库不变；不删除磁盘音频文件。
- 过滤范围与重复报告一致：`--query <查询>` 保留组内任一成员匹配的组；`--sort-by identity|count|quality` 与 `--sort-desc` 排序；`--limit <N>` 按组数截断——仅对最终显示（过滤、排序、截断后）的组执行清理。
- 同步清理持久化队列 `queue_ids`：从队列中剔除被删副本 ID（保持剩余条目顺序），并清理 `queue_skipped` 中指向被删 ID 的跳过标记；删除在单个数据库事务内完成，队列写在删除成功后执行。
- `--dry-run` 不修改数据库与队列，只打印 `Would remove N duplicate tracks`。
- 参数校验：`--prune-duplicates` 与其他一次性模式互斥（退出码 2）；`--sort-by`、`--limit`、`--query`、`--dry-run` 可配合使用，并加入各旗标的允许模式列表；`--help` 在 Library 组列出该旗标；README 命令行表新增一行。
- 规格增量：`cli-launcher` 新增「清理重复副本命令行」需求。

## Capabilities

- `cli-launcher`：`--prune-duplicates` 的一次性模式、过滤/排序/截断语义、试运行、队列清理与冲突校验。

## Non-Goals

- 不删除磁盘音频文件；不新增 JSON 输出或 M3U 导出（复用只读报告模式）。
- 不改变 `--duplicate-report*` 与 TUI 重复浮层的既有行为。
- 不改变重复身份规则与最佳格式质量判定。

## Impact

- `cmd/music-tui/cli_args.go`（旗标、帮助、校验、模式计数、cliArgs 结构）、`cmd/music-tui/main.go`（分发）、`cmd/music-tui/cli_stats.go`（`runPruneDuplicates`，复用 `collectDuplicateGroups` / `filterDuplicateGroups` / `sortDuplicateGroups` / `applyLimitGroups` 与 `store.DeleteTracksByID` / `saveQueueIDs`）。
- `cmd/music-tui/main_test.go`（`TestHelpIsGroupedAndComplete` 旗标清单与分组断言）、新增测试、README、CHANGELOG。
