# Tasks

## 1. 搜索前缀

- [x] `library.SearchFieldRating`、`r:` 解析与区间 / 精确匹配，补充 library 测试
- [x] TUI `searchFieldRating` 别名与 i18n 搜索文案、占位符
- [x] 验证：`go test ./internal/library -count=1`

## 2. 浮层与 CLI 排序

- [x] 最近播放 / 最常播放浮层排序枚举与比较器（未评分倒序仍最后），更新现有全字段循环测试并补评分排序测试
- [x] CLI `--sort-by-field rating`（校验、帮助、补全候选、比较器）与测试
- [x] 验证：`go test ./internal/tui ./cmd/music-tui -count=1`

## 3. 文档与归档

- [x] README 功能表与搜索说明、`go generate ./...` 更新快捷键表与生成块
- [x] 全套门禁：gofmt、go generate、build、vet、test、race（排除 audio）、golangci-lint
- [x] 归档变更、同步 CHANGELOG、`openspec validate --all --strict`
