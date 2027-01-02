## ADDED Requirements

### Requirement: 历史与统计浮层可见曲目整批入队

最近播放、最常播放、重复曲目与收听统计浮层 SHALL 支持 `queue.append_visible`（`A`）：把当前窗口、排序与过滤后显示的曲目按显示顺序整批追加到播放队列末尾（重复曲目取每个显示组的最佳成员，收听统计取当前窗口与过滤下参与统计的曲目），跳过已在队列中的 ID、不在曲库的曲目与列表内重复 ID；没有新增时 SHALL NOT 修改队列与既有撤销快照并提示 `Already in the queue`，可见列表为空时静默 no-op；有新增时记录一次 5 秒撤销快照并提示 `Queued N tracks`。

#### Scenario: 最近播放过滤后整批入队

- **WHEN** 最近播放浮层经搜索过滤后显示 A、B、C 三首且队列为空，用户按 `A`
- **THEN** 队列按 A、B、C 顺序追加三首，状态提示 `Queued 3 tracks`，5 秒内按 `u` 可恢复空队列

#### Scenario: 跳过已在队列的曲目

- **WHEN** 最常播放浮层显示 A、B、C 且队列已含 B，用户按 `A`
- **THEN** 只追加 A 与 C（顺序 A、C），状态提示 `Queued 2 tracks`

#### Scenario: 重复曲目取最佳成员

- **WHEN** 重复曲目浮层显示三个重复组，用户按 `A`
- **THEN** 队列按显示顺序追加三个组各自的最佳格式成员

#### Scenario: 全部重复或无可见曲目

- **WHEN** 显示的曲目全部已在队列中，或浮层无任何可见曲目时用户按 `A`
- **THEN** 队列与既有撤销快照保持不变；全部重复时提示 `Already in the queue`，无可见曲目时无提示且无状态变化
