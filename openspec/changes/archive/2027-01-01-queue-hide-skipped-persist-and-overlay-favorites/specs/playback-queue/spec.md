## ADDED Requirements

### Requirement: 队列隐藏跳过筛选持久化

队列浮层的隐藏跳过视图（`queue.toggle_hide_skipped`）SHALL 持久化到设置键 `queue_hide_skipped`（`1` 开 / `0` 关，缺失或非法值回退关）：开启、关闭、`Esc` 清除过滤或队列操作级联清除隐藏标记时同步写回；重启后恢复为开启状态并在打开队列浮层时重建过滤视图，关闭浮层再次打开时保持。

#### Scenario: 隐藏跳过重启恢复

- **WHEN** 队列含被标记跳过的条目，用户在队列浮层按 `M` 隐藏跳过后退出并重新启动
- **THEN** 启动后 `queue_hide_skipped` 为 `1`，打开队列浮层时跳过条目仍被隐藏

#### Scenario: 清除后写回关

- **WHEN** 隐藏跳过生效时用户按 `M` 关闭或按 `Esc` 清除过滤
- **THEN** `queue_hide_skipped` 写回 `0`，完整队列重新显示
