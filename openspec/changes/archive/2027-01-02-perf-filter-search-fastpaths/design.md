# Design

## 现状与剖析

- `BenchmarkApplyFilter10K/Prefix`（`a:album 5`）约 1.3 ms、8 allocs；
  `BenchmarkApplyFilter10K/LosslessFirst` 约 2.0 ms、5 allocs、770 KB。
- CPU profile：`selectTrackIndicesWithStats` 自身 13% flat（结构体拷贝与循环）、
  `MatchPlays` 30% cum、`matchCond.match/matchText` 20% cum、`losslessFirstIndices`
  32% cum（其中 `strings.ToUpper` 2%、`SanitizeDisplayText` 3.7%）。
- `TrackMatchPlan.MatchPlays(t Track, plays int)` 按值传入约 300 B 的 Track，
  `matchCond.match(t Track, plays)` 与 `matchText(t Track)` 再各复制一次；
  Go 无法跨带指针接收者的接口/函数边界省略该拷贝，内联后在 10k × 词项次调用上
  累积成可观开销。
- `losslessFirstIndices` 每条曲目 `library.QualityOf(t.Format())` →
  `strings.ToUpper(FileFormat)`（已大写仍扫描并可能分配）+ map 查找。

## 方案

1. `library.TrackMatchPlan` 增加 `needsPlays bool`（`NewTrackMatchPlan` 构造时
   任一 token `Field == SearchFieldPlayCount` 即置位）与 `NeedsPlays()`；
   新增 `MatchPlaysPtr(t *Track, plays int) bool`，内部调 `p.conds[i].match(t, plays)`
   （`match`/`matchText` 签名改为 `*Track`）；`MatchPlays` 保留原签名转发
   `MatchPlaysPtr(&t, plays)`，所有既有调用方与测试不变。
2. `selectTrackIndicesWithStats` / `selectDrilldownIndicesWithStats`：
   - `len(tokens) == 0`：直接构造 `positions = 0..len(tracks)-1`（drilldown 只保留
     `ids` 内位置）再走 `applyFormatPreferenceIndices`，跳过计划编译与逐条匹配。
   - 否则 `needsPlays := plan.NeedsPlays()`；循环内仅当 `needsPlays` 为真时调用
     `searchPlayCount(stats, id)`，并调用 `plan.MatchPlaysPtr(&tracks[i], plays)`。
     对 `k:` 词项传 0 与不存在的 map 键结果一致（既有语义）。
3. `trackFormatQuality(t *library.Track) int`：
   - `t.FileFormat` 非空时 `switch` 命中 `FLAC/WAV/WAVE/OGG/OGA/MP3` 直接返回
     质量分；大写未知格式（`isUpperASCII`）返回 0（`ToUpper` 后仍不在表中）；
     含小写或空串回退 `library.QualityOf(t.Format())`（覆盖旧数据与小写存储）。
   - 替换 `losslessFirstIndices` 与 `applyFormatPreferenceIndices` 仅无损分支中的
     `library.QualityOf(t.Format())`；`library.FormatQuality` 仍为唯一质量表
     来源（数值与之一致，由新增单测锁定）。
4. `ContainsFoldPre`：曾尝试用 `strings.IndexByte` 交替查找首字节的两种大小写，
   实测小字符串上比逐字节循环慢（Hit 13→20 ns、FirstByte 7→20 ns），已回退保留
   原实现。

## 实测（本机 Xeon 6133，count=3 中位数）

| 基准 | 前 | 后 | 变化 |
|---|---|---|---|
| `BenchmarkApplyFilter10K/Prefix` | ~1.31 ms | ~0.86 ms | −34% |
| `BenchmarkApplyFilter10K/LosslessFirst` | ~1.98 ms | ~1.46 ms | −26% |
| `BenchmarkSelectTrackIndices10K/Title` | ~1.29 ms | ~0.94 ms | −27% |
| `BenchmarkSelectTrackIndices10K/LosslessFirst` | ~1.98 ms | ~1.54 ms | −22% |
| `BenchmarkSelectTrackIndices10K/Empty` | ~261 µs | ~21 µs | −92% |
| `BenchmarkApplyFilter10K/Empty` | ~27 µs | ~27 µs | 持平 |

分配次数与 B/op 均无变化（仍为 8 / 5 / 10 / 1 allocs）。

## 取舍

- 指针版匹配是新增 API 而非改签 `MatchPlays`，避免改动 CLI、store 与测试中的
  几十处调用点。
- `trackFormatQuality` 不直接读取 `library.FormatQuality` map 而用 switch：map
  查询本身不是瓶颈但需字符串键；数值在单测中与 `library.QualityOf` 对照，若
  未来新增格式需同步两处（已在注释说明）。
- 不做去重身份暂存缓存（需每轮过滤分配键切片，收益低于当前三处改动）。

## 文档职责

无行为契约变化，`skip_specs: true`；`CHANGELOG.md` `[Unreleased] ### Changed`
追加一条性能说明。
