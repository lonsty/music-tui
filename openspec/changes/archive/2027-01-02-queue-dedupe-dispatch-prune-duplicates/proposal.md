# 修复 --dedupe-queue 未分发并新增 --queue-prune-duplicates

## Why

- 缺陷：`--dedupe-queue` 已注册旗标、通过参数校验并在 `cliArgs` 中解析出 `dedupeQueue` 字段，也实现了 `runDedupeQueue`，但 `main.go` 没有任何分发分支：用户运行 `music-tui --dedupe-queue` 会落入 TUI 启动路径而不是一次性去重，文档与规格承诺的行为实际不可达；现有测试只覆盖了参数解析与函数本体，没有拦截缺少分发的问题。
- 新能力：队列中可能有同一歌曲的不同格式文件（如 MP3 与 FLAC 两个 ID 都入队），`--dedupe-queue` 按 ID 精确去重无法处理。用户需要与 `--prune-duplicates` / TUI 重复曲目浮层同语义的队列入口：每组重复歌曲保留最佳格式条目，移除其余副本。

## What Changes

- 修复 `main.go`：在一站式队列分支中、`--queue-prune` 附近分发 `cli.dedupeQueue` 调用 `runDedupeQueue`，使 `--dedupe-queue` 与 `--dry-run` 实际生效并退出，不进入 TUI。
- 新增一次性模式 `--queue-prune-duplicates`：读取持久化 `queue_ids`，把队列中仍在曲库的条目按 `library.DuplicateIdentity` 分组，对成员数 ≥2 的组保留最佳格式条目（`library.QualityOf(Format)` 最高，同质量取队列中最先出现者），移除其余条目；非曲库悬空 ID 与不重复条目保持原位；写回 `queue_ids` 并清理 `queue_skipped` 中被删 ID 的跳过标记（保持剩余顺序）；打印 `Removed N duplicate tracks from the queue` 并退出 0；`--dry-run` 打印 `Would remove N duplicate tracks from the queue` 且不写库；无副本时 N=0 且队列不变。
- 该模式与其他一次性模式互斥（退出码 2）；`--help` 在 Play queue 组列出（`--dedupe-queue` 之后），帮助旗标清单与 README 命令行表新增一行。
- 规格增量：`cli-launcher` 新增「队列按重复身份清理副本命令行」需求，并补充「队列去重命令行」关于实际分发执行的场景。

## Capabilities

- `cli-launcher`：`--dedupe-queue` 的实际分发执行；`--queue-prune-duplicates` 的分组保优、跳过标记清理、试运行与冲突校验。

## Non-Goals

- 不改变 `--dedupe-queue` 按 ID 去重的语义，不改 `--queue-prune` 缺失清理。
- 不改变 TUI 队列浮层行为。

## Impact

- `cmd/music-tui/main.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_queue.go`、测试（含防止 `cliArgs` 字段无分发分支的回归测试）、`README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`。
