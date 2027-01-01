# Tasks

## 1. JSON 结构体与构造

- [x] `cmd/music-tui` 中曲目级 JSON 结构体（searchJSONTrack、playlistTrackJSON、queueJSONTrack、historyJSONEntry、topPlayedJSONEntry、missingFileJSON、duplicateReportJSONTrack、playLogJSONEntry、sessionJSONTrack）新增 `rating` 字段并在构造处填充
- [x] 更新既有 JSON 期望测试
- [x] 验证：`go test ./cmd/music-tui -count=1`

## 2. 新测试与文档

- [x] 新增覆盖全部曲目级 JSON 输出 `rating` 字段的测试（含未评分 0 与已评分非 0、缺失队列条目不受影响）
- [x] README 命令行表更新相关 JSON 行说明
- [x] 全套门禁：gofmt、go generate、build、vet、test、race（排除 audio）、golangci-lint
- [x] 归档变更、同步 CHANGELOG、`openspec validate --all --strict`
