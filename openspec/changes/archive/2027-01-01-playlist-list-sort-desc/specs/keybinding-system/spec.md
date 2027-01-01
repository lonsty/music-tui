## ADDED Requirements

### Requirement: 歌单列表倒序排序键位

键位注册表 SHALL 在歌单列表层作用域把 `playlist.list_sort_desc` 绑定到 `O`，帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域的 `O` SHALL NOT 解析为 `playlist.list_sort_desc`（曲库为 `library.sort_desc`、队列为 `queue.sort_desc`、歌单曲目层为 `playlist.sort_desc`）。

#### Scenario: 歌单列表层解析 O

- **WHEN** 光标位于歌单列表层的歌单上并按 `O`
- **THEN** 解析为 `playlist.list_sort_desc` 并反转当前歌单列表排序方向

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在本地曲库、队列浮层或歌单曲目层按 `O`
- **THEN** 分别解析为 `library.sort_desc`、`queue.sort_desc` 或 `playlist.sort_desc`，不触发 `playlist.list_sort_desc`
