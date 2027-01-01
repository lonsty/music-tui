## 决策

- **字段匹配**：`SearchFieldComment` 使用 `ContainsFoldPre(SanitizeDisplayText(t.Comment), q, qASCII)`，与 `p:` 路径前缀同样先清理控制字符，避免多行备注破坏匹配。
- **默认全文搜索不变**：不带前缀的词项仍只匹配标题/艺术家/专辑艺术家/专辑，避免备注中的常见词造成噪音；需要按备注过滤时显式使用 `c:`。
- **别名**：`internal/tui/search.go` 增加 `searchFieldComment` 别名，测试可引用。

## 风险

- 未知前缀回退为字面全文检索的既有测试不受影响；`c:` 不与现有前缀冲突。
