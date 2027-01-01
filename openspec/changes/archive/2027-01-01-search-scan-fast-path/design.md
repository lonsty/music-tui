# Design

## 现状

`selectTrackIndicesWithStats` 对每首曲目调用 `TrackMatchesTokensPlays(track,
tokens, flags, plays)`，每个 token 调 `tok.matches` → `TrackMatchesQueryPreWithPlays`：
- `SearchFieldAny` 依次 `DisplayTitle()` + `ContainsFoldPre(title/artist/album_artist/album)`；
- `SearchFieldPlayCount` / `Rating` / `Year` / `Duration` 每个 token 每次都要
  `TrimSpace`、`Cut`、`strconv.Atoi`；
- `ContainsFoldPre` 对每字段独立扫描，命中率低，ASCII 快路径在首字节比较失败后
  需要循环推进。

## 方案

1. **查询计划 `TrackMatchPlan`**
   - `NewTrackMatchPlan(tokens []SearchToken, ascii []bool) *TrackMatchPlan`：按
     token 预计算字段、term、ascii 标志、是否否定；把 `k:`/`r:`/`y:`/`d:` 这类
     能预先解析的数值条件编译为闭包（或小型结构体），解析失败直接记成永假 token。
   - `(*TrackMatchPlan).MatchPlays(t Track, plays int) bool`：顺序执行每个已编译
     条件的 AND；否定项取反。语义与 `SearchToken.matches` 完全一致。
   - `TrackMatchesTokensPlays` 在 `len(tokens)==0` 时立即返回 true；否则构建临时
     计划并执行（小查询构造成本可忽略），同时暴露计划构造函数供热循环复用
     （TUI `selectTrackIndicesWithStats` / `selectDrilldownIndicesWithStats`、
     CLI `matchLibraryTracks` 等调用方在循环外建一次计划）。
2. **`ContainsFoldPre` 微优化**：ASCII 快路径首字符匹配前先做一次 `foldASCII` 字节
   比较；内层循环保持原字节比较；尾部限界检查保持不变，确保与 Unicode 参考实现
   逐字节等价（含 `İ` 回退用例）。
3. **标题匹配去清洗**：`SearchFieldTitle` / `SearchFieldAny` 在 `t.Title` 可直接
   参与匹配时（不含控制字符 / 首尾空格的快速判定，复用 `SanitizeDisplayText` 的
   既有逻辑但避免重复调用）直接使用原字符串；否则回退 `DisplayTitle()` 结果。
   由于 `SanitizeDisplayText` 对多数标签已是零分配直通，重点是把「四次字段扫描 +
   一次 DisplayTitle 调用」收敛为一次预计算。

## 取舍

- 不引入曲库级倒排索引：内存占用随曲库线性增长，且标签变更（重扫 / 编辑）需要
  复杂失效逻辑；当前目标只是把每次过滤的常数因子降下来。
- 计划对象每次查询构造一次并可复用，不放在 App 字段上，避免生命周期与失效问题。

## 文档职责

行为契约（`library-browsing` 等）不变，无需 spec delta；CHANGELOG 记录性能对比。
