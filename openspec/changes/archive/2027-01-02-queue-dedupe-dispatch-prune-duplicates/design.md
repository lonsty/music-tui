# Design

## 现状

- `cli_args.go` 定义 `--dedupe-queue`（bool）并解析到 `cliArgs.dedupeQueue`；约束：`--dry-run` 允许列表包含 `dedupeQueueSet`，`modeCount` 列表包含 `dedupeQueueSet`，冲突 switch 有 `case dedupeQueueSet: "--dedupe-queue cannot be combined with other modes"`。
- `cli_queue.go` 的 `runDedupeQueue(st, dryRun, stdout, stderr)` 读取 `queue_ids`，保留每个 ID 首次出现，打印 `Removed N duplicate tracks from the queue` / `Would remove N duplicate tracks from the queue`。
- `main.go` 的一站式队列分支依次是 `--clear-queue`、`--clear-queue-skipped`、`--queue-remove-skipped`、`--queue-skip` 系列、`--queue-remove*`、`--queue-missing-last`、`--queue-prune`、`--queue-insert-search`、`--queue-insert`、`--queue-move`、`--queue-reverse`、`--shuffle-queue`、……；没有 `cli.dedupeQueue`。
- 队列设置键 `queue_ids` / `queue_skipped` 存 JSON 字符串数组；`parseQueueIDs`、`saveQueueIDs`、`queueTrackEntries` 可复用。
- 重复身份 `library.DuplicateIdentity(track)`（小写显示艺术家+专辑+标题）；`library.QualityOf(format)` 给出音质等级。

## 方案

1. **修复分发**：在 `main.go` 的 `if cli.queuePrune` 之前加入：
   ```go
   if cli.dedupeQueue {
       code := runDedupeQueue(st, cli.dryRun, os.Stdout, os.Stderr)
       _ = st.Close()
       os.Exit(code)
   }
   ```
2. **新函数 `runQueuePruneDuplicates`**（`cli_queue.go`）：
   - `queueTrackEntries(st)` 取得 `ids` 与曲库 `byID`；对 `ids` 中存在于曲库的条目按 `library.DuplicateIdentity(tr)` 分组，记录每个身份的首个队列位置与所有位置、各自音质；
   - 仅处理成员数 ≥2 的组：选出音质最高者（同质量取队列中最先出现者）为保留者，其余位置记为删除集合；
   - 遍历原 `ids`，跳过删除集合里的位置，构造 `kept`；`removed = len(ids) - len(kept)`；
   - `dryRun`：打印 `Would remove N duplicate tracks from the queue` 并返回 0；
   - 写回：`removed > 0` 时 `saveQueueIDs(st, kept)`；随后读取 `queue_skipped`，解析 JSON 数组剔除删除集合中被删 ID 的标记（保留其余顺序），有变化时写回（空结果写 `""`）；任何写错误打印 `music-tui: save queue: %v` 并返回 1；
   - 打印 `Removed N duplicate tracks from the queue` 返回 0。
3. **参数**：`prune-duplicates-queue` 旗标名选择 `queue-prune-duplicates`，与现有 `queue-*` 命名一致；在 `cliArgs` 增加 `queuePruneDuplicates bool`；校验同 `dedupeQueueSet`（`--dry-run` 列表、`modeCount`、冲突 switch、说明结束列表）；`--help` 放在 `--dedupe-queue` 下一行。
4. **测试**：
   - `TestRunQueuePruneDuplicates`：队列 `["mp3ID","flacID","soloID","ghost"]` 清理 mp3 副本保留 flac、`queue_skipped` 中被删 ID 移除、悬空 ID 保持；`--dry-run` 不改写；二次运行 `Removed 0`；`queue_skipped` 全被删时写为空。
   - 参数解析/冲突/帮助/README 旗标测试；`TestRunDedupeQueueDispatchedFromMain` 通过守卫测试确保 `cli.dedupeQueue` 在 `main.go` 中被引用（源码级断言），并实际走 `runDedupeQueue`。
   - 回归守卫：新增测试扫描 `main.go` 源码，断言 `cliArgs` 中所有 bool 模式字段（除完成/校验用的辅助字段）均在 `main.go` 中被引用，防止再次漏分发。

## 取舍

- 悬空 ID（曲库已删）不参与分组，保持原位；`--queue-prune` 负责清理。
- 分组保优只删队列条目，不影响曲库与其他引用。
- 仅取一种命名（`--queue-prune-duplicates`）；不新增别名。
