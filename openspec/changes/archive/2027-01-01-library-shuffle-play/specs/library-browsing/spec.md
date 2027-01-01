## ADDED Requirements

### Requirement: 本地曲库随机播放当前列表

本地曲库曲目列表（含搜索过滤、格式偏好、仅收藏筛选、排序与下钻后的显示结果）中触发 `library.shuffle_play`（`S`）SHALL 用与歌单整单随机播放相同的可注入随机源打乱当前显示的曲目顺序，将显示顺序替换为打乱后的顺序并从打乱后的第一首开始播放；既有随机播放序列 SHALL 失效，光标 SHALL 复位到首行。可见曲目为空时 SHALL 无操作且不改变当前播放；SHALL NOT 修改曲库、歌单、统计数据或持久化的播放模式。

#### Scenario: 随机播放过滤结果

- **WHEN** 本地曲库搜索过滤后显示 A、B、C 且用户触发 `library.shuffle_play`
- **THEN** 显示顺序变为 A、B、C 的随机排列并从第一首开始播放，光标位于首行

#### Scenario: 空列表无操作

- **WHEN** 搜索过滤后没有可见曲目且用户触发 `library.shuffle_play`
- **THEN** 当前播放状态与显示内容不变
