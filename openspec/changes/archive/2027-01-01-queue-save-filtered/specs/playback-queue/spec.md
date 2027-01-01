## ADDED Requirements

### Requirement: 队列浮层过滤后另存为歌单

队列浮层中 `queue.save_playlist`（`s`）SHALL 在搜索过滤生效时只把当前显示（过滤后）的队列条目按显示顺序保存为新歌单；未过滤时保存完整队列（缺失曲目由曲库跳过）。可见条目为 0（队列为空或过滤无匹配）时 SHALL 提示 `queue_empty` 且不创建歌单；保存后状态栏 SHALL 显示 `Saved %d tracks to %s`。

#### Scenario: 过滤后只保存可见条目

- **WHEN** 队列为 a、b、c，用户在队列浮层搜索过滤后可见 a 与 c 并按 `s`
- **THEN** 新歌单按顺序只包含 a 与 c，状态提示保存 2 条

#### Scenario: 未过滤保存完整队列

- **WHEN** 队列为 a、ghost、b 且未过滤，用户按 `s`
- **THEN** 新歌单包含 a 与 b（ghost 跳过），状态提示保存 2 条

#### Scenario: 过滤无匹配

- **WHEN** 队列浮层过滤结果为空且用户按 `s`
- **THEN** 提示 `queue_empty` 且不创建新歌单
