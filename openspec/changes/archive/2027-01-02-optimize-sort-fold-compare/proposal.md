# 排序键去分配：单缓冲区折叠键替代逐字段预折叠字符串

## Why

`BenchmarkSortByArtistAlbum10K` 在 1 万首曲目上约 9.5 ms/op、30,004 allocs/op、5.2 MB/op：
`makeSortKey` 为每条曲目的艺术家、专辑、标题各调用一次 `foldASCII`，只要含大写 ASCII
字母就分配一个新字符串（`strings.Builder.Grow` 占分配剖析 99.7%）。这些折叠键字符串
只在排序比较期间存活，属于可避免的临时垃圾。同时 `slices.SortStableFunc` 的比较回调
每次都经由 `sortKeyCompare` 多走一层间接比较。

## What Changes

- `internal/library/sort.go`：每次排序使用一个共享折叠缓冲区 `keyBuffer`，按需
  追加原位 ASCII 折叠后的比较文本；`sortKey` 的字符串字段由 `string` 改为轻量
  `keySpan{off, n int32}`，`makeSortKey` 不再调用 `foldASCII`、每条曲目零分配。
- 比较统一走 `keyBufferCompare`（`bytes.Compare` 两个切片）：`sortKeyCompare` 与
  `sortPrimaryCompare`（`SortTitle` / `SortAlbum` / `SortGenre`）不再比较 string
  头部，语义与旧 `foldASCII` + 字典序比较逐字节一致（非 ASCII 原样保留，匹配
  SQLite `LOWER()`）。`SortTitle` / `SortAlbum` 分支仍先用 `SanitizeDisplayText`
  归一化再写入缓冲区，保持既有差异。
- 保留 `foldASCII` / `sortArtistKey` 原语义；新增 `sortArtistRaw` 与
  `TestKeyBufferFoldedCompareMatchesFoldASCII`（表驱动等价性）以及
  `BenchmarkSortByTitle10K`（非默认排序基准）。
- 规格：纯实现优化、无行为变化（`skip_specs: true`）。

## Capabilities

无新能力；`library-browsing` 等行为契约不变。

## Impact

- `internal/library/sort.go`
- `internal/library/library_test.go`（等价性测试与基准）
- `CHANGELOG.md`
### Non-Goals

- 不改变任何排序顺序、并列回退规则、SQLite 侧 `ORDER BY` 表达式或索引。
- 不改变 `foldASCII` 的行为与可见性（仍保留，测试继续覆盖）。
- 不修改版本号、CHANGELOG 仅添加性能说明条目。

## Capabilities

无新能力；`library-browsing` 等行为契约不变。

## Impact

- `internal/library/sort.go`
- `internal/library/library_test.go`（等价性测试与基准）
- `CHANGELOG.md`
