# 曲库搜索扫描热路径优化（无行为变化的性能改进）

## Why

`BenchmarkSelectTrackIndices10K` / `BenchmarkApplyFilter10K` 在 1 万首曲库下每次
过滤耗时约 1.4–1.9 ms，CPU profile 显示约 80% 时间花在共享搜索匹配上：
`ContainsFoldPre` 逐字段重复做大小写折叠扫描（ANY 字段要依次试 title / artist /
album_artist / album 四个字段），并且每次匹配都经 `DisplayTitle()` /
`SanitizeDisplayText()` 重复清洗同一字符串；`TrackMatchesTokensPlays` 对每个 token
走独立分支。用户每敲一个键都会触发一次全库过滤，优化这里可直接改善搜索输入延迟。

## What Changes

- `internal/library/search.go`：
  - `ContainsFoldPre` 的 ASCII 快路径改为先按字节扫描字母并展开首字符匹配，
    保持与现有实现完全一致的语义（非 ASCII 字节仍回退 Unicode ToLower 路径）。
  - 新增 `TrackMatchPlan`：对一次查询预解析所有 token（字段、负向、play-count
    阈值比较、rating 阈值、year 阈值等可预计算的判定），把逐曲目循环中重复的
    `strconv` / 拆分比较符 / 区间解析提前到查询阶段一次完成；`TrackMatchesTokensPlays`
    保留原签名作为薄封装，内部改用计划执行。
  - 默认（`SearchFieldAny`）字段匹配增加「标题为空时回退路径」的无分配处理，
    避免每次匹配都调用 `DisplayTitle()` 做清洗与扩展名截取。
- 回归测试：对全部字段前缀、否定项、引号短语、k:/r:/y:/d: 比较与区间、空标题
  回退文件名、非 ASCII 文本，断言计划匹配与现有逐 token 参考实现结果逐首一致；
  基准前后对比记录在 CHANGELOG。
- 规格：无行为变化，`skip_specs: true`（搜索语义契约不变）。

## Capabilities

- 无新能力；仅 `library-browsing` 相关的实现性能与内部重构，外部可观察行为不变。

## Non-Goals

- 不改变任何搜索字段、前缀、比较符或分词语义。
- 不修改 TUI / CLI 筛选结果的排序、数量或持久化格式。
- 不引入外部索引或缓存层（保持每次过滤无状态、无额外内存常驻）。

## Impact

- `internal/library/search.go` 及新增测试；`CHANGELOG.md`。
- TUI 本地曲库搜索、队列 / 历史 / 统计浮层搜索与 CLI `--query` 均自动受益。
