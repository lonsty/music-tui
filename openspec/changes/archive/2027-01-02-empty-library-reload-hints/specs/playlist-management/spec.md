## MODIFIED Requirements

### Requirement: 歌单曲目搜索

歌单曲目层级 SHALL 支持与本地曲库相同的 `/` 实时搜索：在 playlist.tracks 作用域触发 `library.search` 打开搜索输入框，输入内容按共享搜索语义（大小写不敏感、支持 `s:` `a:` `t:` `f:` 前缀）过滤当前歌单的曲目列表；`Enter` 播放过滤结果中光标选中的曲目并关闭输入；`Esc` 或 `clear_filter` 清除查询并恢复完整歌单且光标还原到正在播放的曲目（若存在）。搜索输入关闭后，过滤条件 SHALL 在头部显示查询词与 `library.clear_filter` 键位提示；无结果时显示包含查询词的空态与清除提示。仅收藏筛选生效且无查询词时歌单为空，空状态 SHALL 显示筛选空态标题与 `Favorites only` 标签，并给出 `library.clear_filter` 清除提示，SHALL NOT 显示「暂无曲目」与添加曲目提示。歌单内容变化（添加、移除、撤销、重扫）后过滤结果 SHALL 同步更新；离开歌单曲目层级 SHALL 清空歌单内搜索状态。

#### Scenario: 在歌单中输入搜索

- **WHEN** 用户在歌单曲目层级按 `/` 并输入 `blue`
- **THEN** 列表只显示当前歌单中标题、艺术家或专辑包含 `blue` 的曲目
- **AND** 本地曲库的过滤状态不受影响

#### Scenario: 播放搜索结果

- **WHEN** 用户在歌单搜索结果按 `Enter`
- **THEN** 播放选中曲目
- **AND** 列表仍只显示匹配结果且头部显示过滤 chip

#### Scenario: 清除歌单搜索

- **WHEN** 用户在歌单搜索结果中触发 `library.clear_filter` 或按 `Esc`
- **THEN** 查询清空并恢复完整歌单
- **AND** 光标定位到正在播放的曲目（若在歌单中）

#### Scenario: 歌单搜索无结果

- **WHEN** 用户在歌单曲目层级搜索不存在的关键词
- **THEN** 显示包含查询词的空态与清除提示

#### Scenario: 歌单内容变化后刷新过滤

- **WHEN** 歌单搜索生效时，当前歌单的曲目被添加或移除
- **THEN** 过滤结果随最新歌单内容重新计算

#### Scenario: 离开歌单层级清除搜索

- **WHEN** 歌单搜索生效时用户返回歌单列表或切换 Tab
- **THEN** 歌单内搜索状态被清空，再次进入歌单时显示完整曲目

#### Scenario: 空歌单显示重载提示

- **WHEN** 当前歌单没有曲目且没有生效过滤或查询词
- **THEN** 空态显示「暂无曲目」、添加曲目 chip 与 `global.reload` 重载 chip

#### Scenario: 仅收藏筛选无结果

- **WHEN** 当前歌单没有收藏曲目且用户开启「仅收藏」筛选
- **THEN** 列表显示筛选空态标题与 `Favorites only` 标签
- **AND** 空态包含 `library.clear_filter` 的键位提示
- **AND** 不显示「暂无曲目」文案
