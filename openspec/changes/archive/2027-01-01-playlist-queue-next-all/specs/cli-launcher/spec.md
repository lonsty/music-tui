## ADDED Requirements

### Requirement: CLI 搜索入队首旗标

`--search-queue-next` SHALL 在帮助文本中列出且要求非空查询，并可与
`--dry-run`、`--sort-by`、`--sort-desc`、`--limit` 组合使用。

#### Scenario: 帮助可见
- **WHEN** 运行 `--help`
- **THEN** 输出包含 `--search-queue-next`
