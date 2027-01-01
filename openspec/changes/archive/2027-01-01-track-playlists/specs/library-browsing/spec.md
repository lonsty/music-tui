## ADDED Requirements

### Requirement: 曲目信息展示所属歌单

曲目信息浮层 SHALL 在统计行之后显示 `Playlists` 行，按歌单顺序（内置收藏歌单在前，其余按歌单列表顺序）以 `, ` 连接列出包含该曲目的歌单名称；曲目未出现在任何歌单时 SHALL 省略该行。该数据与播放统计一同在打开浮层时加载，加载失败时 SHALL 静默省略且不改变既有字段顺序、滚动与关闭行为。

#### Scenario: 列出所属歌单

- **WHEN** 曲目同时出现在歌单 `Late Night` 与 `Favorites` 中且用户打开其曲目信息浮层
- **THEN** 浮层显示 `Playlists` 行且 `Favorites` 排在 `Late Night` 之前
- **WHEN** 界面语言为中文
- **THEN** 该行标签为 `所属歌单`

#### Scenario: 未属于任何歌单时省略

- **WHEN** 曲目不在任何歌单中
- **THEN** 浮层不显示 `Playlists` 行
