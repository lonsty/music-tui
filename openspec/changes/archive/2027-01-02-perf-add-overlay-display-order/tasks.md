# Tasks

## 1. 实现

- [x] `internal/tui/keys_playlist.go`：显示顺序缓存与无分配 `ovlPlaylistIndexOf`。
- [x] `internal/tui/actions_filter.go`：`dedupTextPart`（`dedupHash` /
      `formatDedupKey`）、`applyFormatPreference` 使用 `trackFormatQuality`。

## 2. 测试与基准

- [x] `internal/tui/add_to_playlist_order_cache_test.go`：缓存与逐次重算顺序一致、
      排序/倒序/反转变化后缓存失效、过滤激活后仍正确。
- [x] `internal/tui/quality_test.go`：去重哈希与显示文本快路径一致性。
- [x] 基准前后对比记录于 `design.md`。
- [x] `go test ./internal/tui -count=1`。

## 3. 文档与门禁

- [x] `CHANGELOG.md` `[Unreleased] ### Changed` 添加性能说明。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive perf-add-overlay-display-order -y` →
      `openspec validate --all --strict`。
