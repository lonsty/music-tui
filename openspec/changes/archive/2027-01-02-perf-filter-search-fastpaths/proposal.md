# 过滤热路径无行为变化性能优化（搜索扫描 + 无损去重）

## Why

`BenchmarkApplyFilter10K` 每次按键过滤 1 万首曲库约 0.85–1.3 ms（前缀查询）与
2.0 ms（无损优先），用户每输入一个字符都会触发一次全库过滤。CPU 剖析显示热点
集中在两块：

1. 搜索扫描：`selectTrackIndicesWithStats` 逐条曲目把整个 `library.Track`
   值（约 300 B）拷贝进 `MatchPlays(t Track, ...)` / `matchCond.match` 调用链，
   每行对每条词项复制一次；空查询仍编译空计划并逐条匹配；没有 `k:` 词项时
   循环内仍做 `stats[id]` 的 map 查询。
2. 格式质量过滤：`losslessFirstIndices` 对每条曲目调用
   `library.QualityOf(t.Format())`，即使 `FileFormat` 已是数据库存储的大写
   格式串，仍执行 `strings.ToUpper` 分配与 `FormatQuality` map 查询。

## What Changes

- `internal/library/search.go`：新增 `TrackMatchPlan.NeedsPlays()`（构造时标记
  是否含 `k:` 词项）与指针版 `MatchPlaysPtr(t *Track, plays int)`；
  `matchCond.match` / `matchText` 改为接受 `*Track`，`MatchPlays` 值版成为转发
  到指针版的薄封装（API 不变）。指针传递消除每次匹配的整结构体拷贝。
- `internal/tui/search.go`：`selectTrackIndicesWithStats` /
  `selectDrilldownIndicesWithStats` 空查询直接生成恒等位置切片并跳过匹配与
  stats 查询；非空查询且 `!plan.NeedsPlays()` 时循环内不查 `stats` map，并改用
  `MatchPlaysPtr(&tracks[i], ...)`。
- `internal/tui/actions_filter.go`：新增 `trackFormatQuality`（数据库大写
  `FileFormat` 直接按已知格式返回质量分，未知大写格式返回 0，空或含小写的旧
  数据回退 `library.QualityOf(t.Format())`），用于 `losslessFirstIndices` 与
  `applyFormatPreferenceIndices` 的仅无损分支；语义与 `library.QualityOf` 一致。
- 规格：纯实现优化、无行为变化（`skip_specs: true`）。

### Non-Goals

- 不改变搜索语义、格式偏好规则、去重身份或持久化格式。
- 不改 `ContainsFoldPre` 的逐字节扫描（实测 `strings.IndexByte` 改写对小字符串
  反而变慢，已放弃）。
- 不改变 `BenchmarkApplyFilter10K/Empty` 的恒等快路径。
- 不修改版本号。

## Capabilities

无新能力；`library-browsing` 等行为契约不变。

## Impact

- `internal/library/search.go`、`internal/tui/search.go`、
  `internal/tui/actions_filter.go`
- 测试：`internal/library/search_plan_test.go`、`internal/tui/quality_test.go`
- `CHANGELOG.md`
