## ADDED Requirements

### Requirement: 歌单排序偏好持久化

歌单曲目层与歌单列表的排序字段与方向偏好 SHALL 持久化到设置键
`playlist_sort_order` / `playlist_sort_desc` 与 `playlist_list_sort` /
`playlist_list_sort_desc`（每次 `o` / `O` 改变时写入），并在应用重启后恢复
为下一次循环与倒序切换的起点；缺失或未知值 SHALL 回退到默认（歌单曲目层为
艺术家/专辑正序，歌单列表为未选择字段）。恢复的偏好 SHALL NOT 自动改写歌单
或歌单曲目的实际顺序，只有用户显式触发排序动作才会持久化新顺序。

#### Scenario: 歌单曲目层排序偏好重启后生效

- **WHEN** 用户在歌单曲目层按 `o` 切到标题排序后退出并重启，再打开该歌单曲目层
- **THEN** 再次按 `o` 直接切到专辑排序而不是重新从艺术家/专辑开始

#### Scenario: 歌单列表排序偏好重启后生效

- **WHEN** 用户在歌单列表层按 `o` 切到曲目数排序后退出并重启，再按 `o`
- **THEN** 下一次按 `o` 切到总时长排序

#### Scenario: 非法值回退

- **WHEN** `playlist_list_sort` 保存了未知字符串
- **THEN** 重启后歌单列表从默认（未选择字段）开始循环
