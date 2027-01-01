## ADDED Requirements

### Requirement: 队列文本列表标记跳过条目

`--queue-tracks` 文本输出 SHALL 在被标记跳过的队列条目行尾追加制表符与
`⊘`（`artist<TAB>title<TAB>path<TAB>⊘`），未跳过条目与 `<N> tracks` 结尾行
MUST 保持原有格式不变。

#### Scenario: 标记跳过条目
- **WHEN** 队列 `[A, B]` 中 B 被 `--queue-skip` 标记跳过并运行 `--queue-tracks`
- **THEN** B 所在行以 `\t⊘` 结尾，A 所在行保持三列格式
