## ADDED Requirements

### Requirement: CLI 搜索匹配曲目插入队首

CLI SHALL 提供 `--search-queue-next <查询>`：按共享搜索语义匹配曲库曲目
（支持 `--sort-by`、`--sort-desc`、`--limit`），把结果按顺序插入持久化队列
头部并跳过已入队 ID，打印 `Queued N tracks next`；支持 `--dry-run` 仅打印
`Would queue N tracks next`；与其他模式组合 MUST 以退出码 2 退出。

#### Scenario: 插入队首
- **WHEN** 队列为 `[B]` 且用户运行 `--search-queue-next A`
- **THEN** 队列变为 `[A, B]` 且打印 `Queued 1 tracks next`
