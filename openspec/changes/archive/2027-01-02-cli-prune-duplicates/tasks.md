# Tasks

## 1. 参数与帮助

- [x] `cmd/music-tui/cli_args.go` 新增 `pruneDuplicates` 字段、`--prune-duplicates` 旗标与 Library 组帮助行；加入 `--sort-by` / `--limit` / `--query` / `--dry-run` 允许列表、`validDuplicateSortBy` 分支、`modeCount` 与冲突 switch；返回结构体赋值。
- [x] `cmd/music-tui/main.go` 分发 `cli.pruneDuplicates`。

## 2. 实现与文档

- [x] `cmd/music-tui/cli_stats.go` 新增 `runPruneDuplicates`（过滤/排序/截断、收集非最佳副本、`--dry-run`、`store.DeleteTracksByID`、队列 `queue_ids` 与 `queue_skipped` 清理、输出行）。
- [x] README 命令行表新增 `--prune-duplicates` 行；CHANGELOG `[Unreleased]` 新增条目。

## 3. 测试与验证

- [x] 新增 `cmd/music-tui/main_prune_duplicates_test.go` 并更新 `TestHelpIsGroupedAndComplete` 旗标清单/分组断言。
- [x] 运行 `gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`timeout 400 golangci-lint run ./...`。
- [x] `openspec validate cli-prune-duplicates --strict` 后归档并 `openspec validate --all --strict`。
