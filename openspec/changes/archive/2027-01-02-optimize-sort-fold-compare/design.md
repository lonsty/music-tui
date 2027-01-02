# Design

## 现状与剖析

- `sortKey`：`artist/album/title` 为分别分配的已折叠字符串，`makeSortKey` 调
  `sortArtistKey`（→ `foldASCII`）、`foldASCII(t.Album)`、`foldASCII(t.Title)`。
- 1 万首曲目中大多数元数据含大写字母，`foldASCII` 走 `strings.Builder` 路径，
  每条曲目 3 次分配 → `BenchmarkSortByArtistAlbum10K` 30,004 allocs/op、5.2 MB/op；
  分配剖析 99.7% 来自 `strings.Builder.Grow`。
- 非默认排序（`SortTitle` / `SortAlbum` / `SortGenre`）同样为每条曲目预折叠字符串。

## 方案（演进过程）

1. 第一版把 `sortKey` 字段改为原始字符串并在比较时逐字节 `foldASCIICompare`。
   结果：分配从 30,004 降到 4（keys / orderIdx / visited / 输入拷贝），但每次比较
   都要重新逐字节折叠且多出大量相等性判断；耗时 9.5ms → 9.1–9.7ms，收益不稳定。
2. 最终版改为「每次排序一个折叠缓冲区 + 轻量 span 键」：

   ```go
   type keySpan struct { off, n int32 }
   type keyBuffer struct { data []byte }
   func (b *keyBuffer) add(s string) keySpan        // 追加并就地做 ASCII 折叠
   func keyBufferCompare(buf []byte, a, b keySpan) int // bytes.Compare 两个切片
   ```

   - `sortKey` 的 `artist/album/title/genre` 改为 `keySpan`，结构体更小、比较直接
     走 `bytes.Compare`（memcmp 级实现），没有每键分配。
   - `sortKeyBuffer.data` 预估 `48 B/曲目` 一次性分配（10k 约 0.5 MB），排序结束即
     整体回收；`add` 只在 ASCII 大写处做原地折叠，语义与 `foldASCII`（SQLite
     `LOWER()` 只折 ASCII）完全一致；非 ASCII 字节原样保留。
   - `SortTitle` / `SortAlbum` 分支仍先用 `SanitizeDisplayText` 归一化，再 `add`
     折叠进同一缓冲区（保持原有 `SanitizeDisplayText` 语义差异）。
   - `sortPrimaryCompare` / `sortKeyCompare` 接收 `buf []byte` 并用
     `keyBufferCompare` 比较。
3. 保留 `foldASCII` 与 `sortArtistKey` 原语义供现有测试与引用使用；新增
   `sortArtistRaw` 供键构建。

## 实测（本机 Xeon 6133）

| 基准 | 前 | 后 |
|---|---|---|
| `BenchmarkSortByArtistAlbum10K` | ~9.5 ms, 5.2 MB, 30,004 allocs | ~7.9–8.3 ms, 4.9 MB, 5 allocs |
| `BenchmarkSortByArtistAlbum10KSorted` | ~6.2 ms, 30,004 allocs | ~4.3–4.7 ms, 5 allocs |
| `BenchmarkSortByTitle10K`（新增） | — | ~10.2 ms, 5 allocs |

## 取舍

- 不做 map 去重字符串（相同艺术家/专辑占比高时能再省内存，但引入哈希和额外
  常驻结构，收益与复杂度不成比例）。
- 不改 `slices.SortStableFunc` 的索引置换结构，也不改 SQLite `ORDER BY` 表达式；
  排序结果与旧实现逐项一致（由现有 `TestSortByArtistAlbumMatchesOldComparator`
  与新增 `TestKeyBufferFoldedCompareMatchesFoldASCII` 锁定）。

## 文档职责

无行为契约变化，`skip_specs: true`；CHANGELOG 在 `[Unreleased] ### Changed`
追加一条性能说明（该小节已存在，符合 `TestChangelogStructure`）。
