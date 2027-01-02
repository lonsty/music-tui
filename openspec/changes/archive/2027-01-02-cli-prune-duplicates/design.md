# Design

## 现状

- `cli_stats.go` 中 `collectDuplicateGroups(st)` 返回 `duplicateTrackGroup{Artist, Album, Title, BestFormat, BestIndex, Tracks}`，最佳成员由 `library.DuplicateGroups` 按 `library.QualityOf(Format)` 选出（同质量取先出现者）。
- 重复报告模式共享 `filterDuplicateGroups(groups, query)`、`sortDuplicateGroups(groups, sortBy)`（含 `--sort-desc` 的 `reverseIfSortDesc`）与 `applyLimitGroups(groups, limit)`。
- `store.DeleteTracksByID(ids)` 在单事务内删除 `tracks` 行（分批 500）并执行 `orphanDeleteStatements()`（歌单行、历史、统计、播放日志、续播位置、`lyrics_offset.*`），返回实际删除的曲目行数。
- 持久化队列为 `settings` 表 `queue_ids`（JSON 字符串数组）；跳过标记为 `queue_skipped`（JSON 字符串数组，按队列顺序）；CLI 已有 `parseQueueIDs`、`saveQueueIDs`、`encodeQueueSkippedIDs`（`cli_queue.go`）。

## 方案

1. **收集可删 ID**：`runPruneDuplicates(st, query, sortBy, limit, dryRun, stdout, stderr)` 调用 `collectDuplicateGroups` 后依次过滤、排序、截断；对每个显示组跳过 `BestIndex` 成员，把其余成员 ID 去重收集（参照 TUI `duplicatesRemovableIDs` 的语义：组/成员顺序，跳过空 ID 与重复 ID）。
2. **试运行**：`dryRun` 只打印 `Would remove N duplicate tracks`（N 为可删副本 ID 数）并返回 0，不读写数据库。
3. **删除**：调用 `st.DeleteTracksByID(ids)`；返回错误打印 `music-tui: prune duplicates: <err>` 并退出 1。
4. **队列清理**：删除成功后读取 `queue_ids`，按 `removedIDs` 集合保持顺序过滤；仅当确有变化时 `saveQueueIDs`。随后读取 `queue_skipped`，解析 JSON 数组并剔除已删 ID（保留其余标记与顺序），仅当变化时写回（空结果写 `""`）。队列写入失败打印 `music-tui: save queue: <err>` 并退出 1（曲库删除已提交，与现有 CLI 队列命令错误处理一致）。
5. **输出**：打印 `Removed N duplicate tracks`（N 为 `DeleteTracksByID` 返回的曲目行数），退出 0。无重复组时打印 `Removed 0 duplicate tracks` 且不写库。
6. **参数校验**：新增 `pruneDuplicates bool` 字段与 `--prune-duplicates` 旗标（usage：`remove non-best duplicate copies from the library and exit (with --dry-run)`）；帮助文本放在 Library 组 `--prune-missing` 之后；加入 `--sort-by`、`--limit`、`--query`、`--dry-run` 允许列表与 `--sort-by` 的 `validDuplicateSortBy` 分支；加入 `modeCount` 列表并在冲突 switch 中输出 `--prune-duplicates cannot be combined with other modes`。
7. **分发**：`main.go` 在 `pruneMissing` 之后调用 `runPruneDuplicates`。
8. **文档与测试**：README 命令行表新增 `--prune-duplicates` 行；`TestHelpIsGroupedAndComplete` 旗标清单加入；新增 `cmd/music-tui/main_prune_duplicates_test.go` 覆盖解析/冲突、保留最佳成员并清理引用、过滤排序截断、`--dry-run`、队列与跳过标记清理、空曲库与无重复、二次运行幂等。

## 取舍

- 只删曲库记录不删文件，与 TUI `X` 及 `--prune-missing` 一致。
- 不要求交互确认：CLI 是显式一次性命令，破坏性操作由 `--dry-run` 预览，与 `--prune-missing` 相同。
- 队列清理与 TUI `applyDuplicatesRemoved` 对齐（同序剔除 + 跳过标记剪枝），但不处理正在播放的曲目（CLI 无播放器）。
- 不新增 `--prune-duplicates-json`：需要机器可读结果时先运行 `--duplicate-report-json` 或 `--dry-run` 预览。
