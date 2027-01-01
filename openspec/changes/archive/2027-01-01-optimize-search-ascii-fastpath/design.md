# Design: optimize-search-ascii-fastpath

## 决策

- **保留 `ContainsFoldPre(s, q, qASCII)` 签名**：调用方（`TrackMatchesQueryPre`、`SearchTermsMatch`）已预计算一次查询的 `IsASCII(q)`。函数内部当 `qASCII` 为真时直接进入 ASCII 快路径：对 `s` 逐字节检查，若发现 >= 0x80 立即切换到现有 `strings.ToLower` 慢路径（仅此时才需要分配）；否则在纯 ASCII 上做无分配的大小写不敏感子串匹配（首字节用 `strings.IndexByte` 双探针定位候选位置，与现有实现相同，但不再先调用 `IsASCII(s)` 全扫）。
- **单次扫描**：ASCII 快路径在候选定位前不需要完整扫描 `s`：`strings.IndexByte` 已用 SIMD 定位首字节；发现非 ASCII 时立即回退。因此去掉单独 `IsASCII(s)` 调用不改变正确性。
- **可测试性**：保持 `ContainsFold` 导出行为不变；等价性测试用表格覆盖空串、单字节、大小写混合、非 ASCII 前后缀、超长串。

## 备选方案

- 缓存每首曲目的规范化字段（lower-cased title/artist/album）：需要跨层维护缓存失效，改动大，后续独立变更。
- 使用 `strings.EqualFold` 或 `unicode.SimpleFold`：逐 rune 折叠反而更慢，放弃。

## 文档职责

无用户可见文档变化；性能前后数据写入提交说明。行为契约不变，`openspec/specs/` 无需修改。
