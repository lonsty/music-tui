# Proposal: optimize-search-ascii-fastpath

## Why

实测 10K 曲库搜索过滤（`BenchmarkApplyFilter10K/Prefix` 约 1.54ms/次、`BenchmarkSelectTrackIndices10K/Title` 约 1.68ms/次）的 CPU 采样显示热点集中在共享搜索匹配路径：`ContainsFoldPre` 对每个候选字段每次调用都重新执行 `IsASCII(s)`（全串逐字节扫描，约占 12%），随后 `strings.Contains(strings.ToLower(s), q)` 在非 ASCII 分支又分配两份字符串（10K 曲目搜索 82KB/次、6 allocs/op）；`DisplayTitle()`/`SanitizeDisplayText()` 在每次比较时重复做同样的 ASCII 检测（约占 13%）。这些字符串在一次过滤扫描中对每首曲目会被多个词项、多个字段重复检查，属于成熟搜索引擎会预先规范化的典型浪费。

## What Changes

- `internal/library/search.go`：`ContainsFoldPre` 在 `qASCII == true` 时对 `s` 做一次线性、无分配的 ASCII 大小写不敏感子串匹配（ASCII 快路径），仅当 `s` 含非 ASCII 字节才退回 `strings.ToLower` 折叠分支；结果与现有语义完全一致（含单字节、短串、`q` 为空等边界）。
- `ContainsFold`、`TrackMatchesQueryPre`、`SearchTermsMatch` 复用该实现；10K 搜索路径分配应降为零（除结果切片）。
- 新增/扩展基准与等价性测试：随机 ASCII/非 ASCII 混合字符串对比 `strings.Contains(strings.ToLower(s), q)` 参考实现逐例一致；基准 `BenchmarkApplyFilter10K/Prefix` 与 `BenchmarkSelectTrackIndices10K/Title` 前后对比 ns/op 与 allocs/op。
- 无行为规格变化（纯实现优化，搜索结果集合与顺序不变）。

## Capabilities

无行为变化，纯性能优化；不新增或修改 `openspec/specs/` 行为规格。

## Non-Goals

- 不引入 Unicode 大小写折叠（`uber` 仍不匹配 `Über`），不改变搜索分词、前缀、排除语义。
- 不改动分词器结构或引入索引缓存（另立变更评估）。
- 不修改 CLI/TUI 调用点（它们已走 `library` 共享实现）。

## Impact

- 代码：`internal/library/search.go`、`internal/library/search_test.go`、`internal/library/bench_test.go`（新增）
- 不受影响：搜索语义、排序、渲染输出、已有基准结果
