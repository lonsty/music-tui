# Tasks

## 1. 实现

- [x] `internal/library/search.go`：`TrackMatchPlan.needsPlays` / `NeedsPlays()` /
      `MatchPlaysPtr`，`matchCond.match`、`matchText` 改为 `*Track`。
- [x] `internal/tui/search.go`：空查询恒等位置快路径、`NeedsPlays()` 跳过 stats
      核对、`MatchPlaysPtr` 指针匹配。
- [x] `internal/tui/actions_filter.go`：`trackFormatQuality` / `isUpperASCII`
      替换 `losslessFirstIndices` 与仅无损分支的 `library.QualityOf(t.Format())`。

## 2. 测试与基准

- [x] `internal/library/search_plan_test.go`：`TestTrackMatchPlanNeedsPlays`、
      `TestMatchPlaysPtrMatchesValueMatcher`。
- [x] `internal/tui/quality_test.go`：`TestTrackFormatQualityMatchesQualityOf`。
- [x] 基准前后对比见 `design.md`（`ApplyFilter Prefix` 1.31→0.86 ms、
      `LosslessFirst` 1.98→1.46 ms、`SelectTrackIndices Empty` 261→21 µs）。
- [x] 验证：`go test ./internal/library ./internal/tui -count=1`。

## 3. 文档与门禁

- [x] `CHANGELOG.md` `[Unreleased] ### Changed` 添加性能说明。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive perf-filter-search-fastpaths -y` →
      `openspec validate --all --strict`。
