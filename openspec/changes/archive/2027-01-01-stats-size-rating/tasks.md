# Tasks

## 1. 曲库统计

- [x] `runStats` 新增 `Total size`、`Rated`、`Rating distribution` 行；`runStatsJSON` 新增 `rated` 与 `rating_distribution`
- [x] 更新既有统计测试期望并新增评分分布 / 文件大小测试
- [x] 验证：`go test ./cmd/music-tui -count=1`

## 2. 收听统计摘要

- [x] `runListeningStats` 新增 `Tracks listened` 摘要行（受查询与窗口影响）
- [x] 补充聆听统计测试
- [x] 验证：`go test ./cmd/music-tui -count=1`

## 3. 文档与归档

- [x] README 命令行表更新 `--stats` / `--stats-json` / `--listening-stats` 说明，`go generate ./...`
- [x] 全套门禁：gofmt、go generate、build、vet、test、race（排除 audio）、golangci-lint
- [x] 归档变更、同步 CHANGELOG、`openspec validate --all --strict`
