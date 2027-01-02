# 浮层搜索共享编译匹配计划

## Why

`TrackMatchPlan` 已在本地曲库与歌单曲目扫描（`selectTrackIndicesWithStats`、
`selectDrilldownIndicesWithStats`）和 CLI 只读列表中使用，把分词、ASCII 判定和
`k:` / `r:` / `y:` / `d:` 数值条件解析提升到扫描循环之外。但 TUI 各浮层的过滤
（队列、最近播放、最常播放、重复曲目）仍在逐条曲目调用 `matchTrackQueryInStats`
→ `MatchTrackQueryPlays`，每次调用都重新分词并重新解析数值条件；在较大的队列、
历史或重复组里每次键入一个字符都会重复这些工作。这是纯实现优化，外部行为不变。

## What Changes

- `internal/tui/search.go` 增加 `compileTrackQuery(raw)` 与 `planMatchTrack(plan, t, plays)`
  共享助手（空查询返回 nil 计划，匹配一切；否则返回一次编译的 `TrackMatchPlan`）。
- `queueMatches`、`recentMatches`、`topPlayedMatches` 保留签名与语义，但内部走编译计划；
  `rebuildQueueVisibleFilter`、`rebuildRecentFiltered`、`rebuildTopPlayedFiltered`、
  `rebuildDuplicatesDisplay` 在循环外编译一次查询，再对每个候选调用 `MatchPlays`，
  避免逐曲目重复分词/解析。
- 重复曲目组匹配在循环外按 `a.dupQuery` 编译一次计划，组内成员逐个匹配。
- 新增回归测试：证明浮层过滤路径与旧逐条参考实现结果一致（含多词 AND、`-` 排除、
  短语、`k:` 区间、`r:` 精确、非 ASCII），并新增基准 `BenchmarkQueueFilter200`
  对比编译前后（编译计划应减少每键分配）。

## Capabilities

纯性能/实现重构，行为规格不变（`skip_specs: true`）。

## Non-Goals

- 不改变任何搜索语义（字段前缀、短语、否定、数值区间、空标题回退）。
- 不改变 `matchTrackQueryInStats` 等既有助手的签名，测试可继续调用。
- 不引入缓存字段到 `App` 状态；计划在每个过滤重建函数内局部编译。

## Impact

- `internal/tui/search.go`、`internal/tui/queue.go`、`internal/tui/recent.go`、
  `internal/tui/top_played.go`、`internal/tui/duplicates.go`、测试与基准；无需
  改动 README 文档与规格文件。
