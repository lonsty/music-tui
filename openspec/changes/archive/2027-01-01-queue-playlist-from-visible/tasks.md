# Tasks

- [x] 1.1 `cli_args.go`：`--query` / `--sort-by` / `--limit` 允许列表加入 `--save-queue-playlist`；帮助文本更新
- [x] 1.2 `cli_queue.go`：`runSaveQueuePlaylist` 增加 query / sortBy / limit 参数并在 dry-run 与写入路径共用过滤排序截断；`main.go` 调用点更新
- [x] 2.1 测试：过滤、排序、`--sort-desc`、`--limit`、dry-run 预览、空结果、参数错误（`--query` 空串 / 非法 `--sort-by`）
- [x] 2.2 README 命令行表说明；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档 `cli-launcher` 规格；CHANGELOG；`openspec validate --all --strict`
