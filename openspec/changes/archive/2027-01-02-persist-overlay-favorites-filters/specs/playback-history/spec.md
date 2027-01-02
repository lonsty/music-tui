## MODIFIED Requirements

### Requirement: 浮层仅收藏筛选

最近播放、最常播放、重复曲目与收听统计浮层 SHALL 支持 `F`（`library.only_favorites`）仅收藏筛选：开启后只显示收藏集合中的条目（重复组任一成员在收藏中即保留；收听统计只统计收藏曲目的播放日志并同步重算），可与 `/` 搜索与 `d` 时间窗口叠加；标题显示本地化仅收藏标签，状态栏显示开关提示；`Esc` 依次清除搜索、再清除仅收藏、最后关闭浮层。筛选 SHALL 分别持久化到设置键 `recent_favorites_only`、`top_played_favorites_only`、`duplicates_favorites_only`、`listening_stats_favorites_only`（`1` 开 / `0` 关，缺失或非法值回退关）：按 `F` 切换、`Esc` 清除仅收藏、清空历史或统计时同步写回；关闭浮层保持状态，重启后恢复并重建过滤。收藏集合加载或成员变更后 SHALL 重算筛选并夹紧光标；无命中时显示本地化空态。

#### Scenario: 最近播放仅收藏

- **WHEN** 最近播放浮层打开且收藏集合含 1 首曲目，用户按 `F`
- **THEN** 只显示该收藏曲目，标题显示仅收藏标签，状态栏提示开启，`recent_favorites_only` 为 `1`

#### Scenario: 与搜索叠加并在关闭后重置

- **WHEN** 最近播放浮层仅收藏开启时按 `/` 输入查询，随后按 `Esc` 两次再关闭并重新打开
- **THEN** 第一次 `Esc` 清除查询保留仅收藏，第二次 `Esc` 清除仅收藏并写回 `recent_favorites_only` 为 `0` 且浮层保持打开；再次按 `F` 开启后关闭并重新打开浮层仍保留仅收藏

#### Scenario: 重启恢复各浮层仅收藏

- **WHEN** 用户分别在最近播放、最常播放、重复曲目与收听统计浮层开启仅收藏后退出并重新启动
- **THEN** 四个对应设置键均为 `1`，重新打开各浮层时仍只显示收藏条目

#### Scenario: 清空历史或统计写回关

- **WHEN** 最近播放浮层仅收藏开启时用户清空播放历史，或最常播放浮层仅收藏开启时用户清空播放统计
- **THEN** 对应浮层的仅收藏被重置且 `recent_favorites_only` / `top_played_favorites_only` 写回 `0`

#### Scenario: 收听统计仅收藏

- **WHEN** 收听统计浮层中用户按 `F`
- **THEN** 只统计收藏曲目的播放日志并重算总播放次数与排行，再次按 `F` 恢复全部统计
