## ADDED Requirements

### Requirement: 可见曲目整批加入队列

本地曲库曲目列表（含下钻、搜索过滤、排序与仅收藏筛选后的结果）与歌单曲目层 SHALL 支持 `queue.append_visible`（`A`）：按当前显示顺序把每一条可见曲目的 ID 追加到播放队列末尾，跳过已在队列中的 ID 与可见列表内重复的 ID，忽略空 ID；没有新增任何条目时 SHALL NOT 修改队列、SHALL NOT 覆盖既有撤销快照并提示重复（列表为空时静默 no-op）。新增条目时 SHALL 拍一次 5 秒撤销快照并显示包含新增数量的本地化状态提示。

#### Scenario: 搜索过滤后整批入队

- **WHEN** 本地曲库曲目列表经搜索过滤后显示 A、B、C 三首且队列为空，用户按 `A`
- **THEN** 队列按 A、B、C 顺序追加三首，状态提示 `Queued 3 tracks`，5 秒内按 `u` 可恢复空队列

#### Scenario: 跳过已在队列的曲目

- **WHEN** 队列已含 B，过滤结果显示 A、B、C，用户按 `A`
- **THEN** 只追加 A 与 C（顺序 A、C），状态提示 `Queued 2 tracks`

#### Scenario: 全部重复或无可见曲目

- **WHEN** 过滤结果中的曲目全部已在队列中（或过滤结果为空）
- **THEN** 队列与撤销快照不变；全部重复时提示重复
