# Tasks

## 1. 实现

- [x] `internal/library/sort.go`：新增 `keySpan` / `keyBuffer` / `keyBufferCompare`；
      `sortKey` 字符串字段改为 span；`makeSortKey` 写入共享缓冲区（零分配）。
- [x] `sortKeyCompare` 与 `sortPrimaryCompare` 改用 `keyBufferCompare`；新增
      `sortArtistRaw`，保留 `foldASCII` 与 `sortArtistKey` 原语义。

## 2. 测试与基准

- [x] `internal/library/library_test.go`：新增 `TestKeyBufferFoldedCompareMatchesFoldASCII`
      表驱动等价性测试；现有排序测试全部通过。
- [x] 基准对比：`go test ./internal/library -run '^$' -bench 'BenchmarkSortByArtistAlbum10K' -benchmem -count=1`
      新增 `BenchmarkSortByTitle10K`；`BenchmarkSortByArtistAlbum10K` 30,004 → 5 allocs、9.5ms → ~8.0ms。
- [x] 验证：`go test ./internal/library/... -count=1`。

## 3. 文档与门禁

- [x] `CHANGELOG.md` 添加性能说明条目（保持 `TestChangelogStructure` 通过）。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive optimize-sort-fold-compare -y` → `openspec validate --all --strict`。
