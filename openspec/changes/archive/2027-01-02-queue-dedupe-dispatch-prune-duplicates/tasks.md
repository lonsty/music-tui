# Tasks

## 1. 修复与实现

- [x] `cmd/music-tui/main.go` 增加 `cli.dedupeQueue` 分发并调用 `runDedupeQueue`。
- [x] `cmd/music-tui/cli_args.go` 新增 `queue-prune-duplicates` 旗标（字段、usage、帮助行、`dryRun`/`modeCount`/冲突校验、结构体赋值）。
- [x] `cmd/music-tui/cli_queue.go` 新增 `runQueuePruneDuplicates`（分组保优、悬空与不重复条目保持、`queue_skipped` 清理、`--dry-run`、输出行）。

## 2. 文档

- [x] README 命令行表新增 `--queue-prune-duplicates` 行；CHANGELOG `[Unreleased]` 新增修复与功能条目。

## 3. 测试与验证

- [x] 新增 `cmd/music-tui/main_queue_prune_duplicates_test.go`：参数/冲突/帮助、清理与跳过标记、`--dry-run`、幂等、空队列、`main.go` 分发守卫（`dedupeQueue` 与所有模式字段均可分发）。
- [x] 更新 `TestHelpIsGroupedAndComplete`（若旗标清单需要）。
- [x] 运行 `gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`timeout 400 golangci-lint run ./...`；`openspec validate queue-dedupe-dispatch-prune-duplicates --strict` 后归档并 `openspec validate --all --strict`。
