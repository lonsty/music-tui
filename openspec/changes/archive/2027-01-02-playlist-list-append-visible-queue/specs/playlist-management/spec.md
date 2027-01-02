## ADDED Requirements

### Requirement: 歌单列表整批入队

歌单列表层级 SHALL 支持 `queue.append_visible`（`A`）：按当前显示顺序（名称查询与仅缺失过滤后）展开每个可见歌单的有效曲目（跳过不在曲库的孤立引用），组成一个列表后整批追加到播放队列末尾，跳过已在队列中的 ID 与列表内重复 ID；没有新增时 SHALL NOT 修改队列与既有撤销快照并提示 `Already in the queue`，无可见歌单或可见歌单均无有效曲目时静默 no-op；有新增时记录一次 5 秒撤销快照并提示 `Queued N tracks`；加载存储失败时提示加载错误且不改动队列。

#### Scenario: 按显示顺序整批入队

- **WHEN** 歌单列表显示歌单 Alpha（a1、a2）与 Beta（b1）且队列为空，用户按 `A`
- **THEN** 队列按 a1、a2、b1 顺序追加三首，状态提示 `Queued 3 tracks`，5 秒内按 `u` 可恢复空队列

#### Scenario: 跳过已在队列的曲目

- **WHEN** 可见歌单展开为 a1、a2、b1 且队列已含 a2，用户按 `A`
- **THEN** 只追加 a1 与 b1（顺序 a1、b1），状态提示 `Queued 2 tracks`

#### Scenario: 过滤后只入队可见歌单

- **WHEN** 歌单列表仅缺失过滤生效且只有含缺失曲目的歌单可见，用户按 `A`
- **THEN** 只追加该可见歌单中的有效曲目，被过滤隐藏的歌单不加入队列

#### Scenario: 全部重复或无可见歌单

- **WHEN** 可见歌单的曲目全部已在队列中，或列表无任何可见歌单时用户按 `A`
- **THEN** 队列与既有撤销快照保持不变；全部重复时提示 `Already in the queue`，无可见歌单时无提示且无状态变化
