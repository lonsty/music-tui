## ADDED Requirements

### Requirement: CLI 队列跳过标记

CLI SHALL 提供可重复的 `--queue-skip <路径>` 与 `--queue-unskip <路径>`
旗标：前者把仍在持久化队列中的对应曲库曲目标记为跳过（写入 `queue_skipped`
设置），后者清除其跳过标记；未知路径或不在队列中的路径 MUST 被忽略且不报错。
命令 SHALL 打印 `Skipped N queued tracks` / `Unskipped N queued tracks`
（`--dry-run` 时打印 `Would skip ...` / `Would unskip ...` 且不写入）；两个
旗标可同时使用（同一路径同时出现时以取消跳过为准）；与其他模式组合时 MUST
以退出码 2 退出。

#### Scenario: 标记与取消跳过
- **WHEN** 队列包含曲目 A、B，用户运行 `--queue-skip B` 后再运行 `--queue-unskip B`
- **THEN** 第一次打印 `Skipped 1 queued tracks` 且 `--queue-json` 中 B 的 `skipped` 为 true，第二次打印 `Unskipped 1 queued tracks` 且 B 的 `skipped` 为 false

#### Scenario: 忽略未知或未入队路径
- **WHEN** 用户运行 `--queue-skip /not/in/library.mp3` 或对未入队曲目执行 `--queue-skip`
- **THEN** 打印 `Skipped 0 queued tracks` 且不改变 `queue_skipped`

#### Scenario: 预览模式不写入
- **WHEN** 用户运行 `--queue-skip B --dry-run`
- **THEN** 打印 `Would skip 1 queued tracks` 且 `queue_skipped` 保持不变
