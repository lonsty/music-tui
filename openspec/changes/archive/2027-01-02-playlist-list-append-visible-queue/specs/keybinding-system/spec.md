## MODIFIED Requirements

### Requirement: 可见曲目整批入队键位

键位注册表 SHALL 在本地曲库曲目列表、歌单列表、歌单曲目层、专辑 / 艺术家 / 曲风分组视图以及最近播放、最常播放、重复曲目与收听统计浮层作用域把 `queue.append_visible` 绑定到 `A`，帮助浮层与 README 生成键位表 SHALL 列出该绑定；队列、帮助、信息浮层与浮层搜索输入子作用域 SHALL NOT 把 `A` 解析为 `queue.append_visible`（搜索输入态继续作为文本输入）。

#### Scenario: 曲目列表层解析 A

- **WHEN** 本地曲库或歌单曲目层用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 分组视图解析 A

- **WHEN** 专辑、艺术家或曲风分组视图用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 歌单列表解析 A

- **WHEN** 歌单列表层级用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 浮层解析 A

- **WHEN** 最近播放、最常播放、重复曲目或收听统计浮层打开时按下 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 搜索输入态不触发

- **WHEN** 最近播放浮层搜索输入态下用户输入大写 `A`
- **THEN** 该字符进入搜索输入框，不解析为 `queue.append_visible`

#### Scenario: 其他作用域不受影响

- **WHEN** 队列、帮助或曲目信息浮层打开时按 `A`
- **THEN** 不解析为 `queue.append_visible`
