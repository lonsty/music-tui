## MODIFIED Requirements

### Requirement: 过滤空态说明与清除提示

当本地曲库的曲目列表、下钻列表或专辑/艺术家/曲风分组视图因生效中的筛选
（「仅收藏」或「最近添加」时间窗口）而没有可见条目、且没有搜索查询词时，空状态
SHALL 显示本地化的筛选空态标题，列出当前生效的筛选标签，并显示由键位注册表
生成的 `library.clear_filter` 清除提示（`Esc`）；SHALL NOT 显示通用空库文案
`no_tracks_hint` 或直接提示去设置重载。没有生效筛选且曲库为空时 SHALL 保持原
`no_tracks_hint` 空态（文案引导使用重新加载曲库或打开设置，不要求在设置中重载），并由键位注册表生成 `Ctrl+R` 重载曲库与设置提示 chip。清除提示触发后 SHALL 清除对应筛选并恢复列表。

#### Scenario: 本地曲目列表仅收藏无结果

- **WHEN** 本地曲库有曲目但都未加入收藏，用户开启「仅收藏」筛选
- **THEN** 曲目列表显示筛选空态标题与 `Favorites only` 标签
- **AND** 空态包含 `library.clear_filter` 的键位提示
- **AND** 不显示 `no_tracks_hint`

#### Scenario: 本地曲目列表最近添加窗口无结果

- **WHEN** 最近添加时间窗口内没有任何曲目，用户开启该窗口筛选
- **THEN** 空态显示筛选空态标题与 `Added: last ...` 标签及清除提示
- **WHEN** 用户按 `Esc`
- **THEN** 时间窗口关闭且列表恢复显示全部曲目

#### Scenario: 下钻列表与分组视图过滤空态

- **WHEN** 下钻曲目列表或专辑/艺术家/曲风分组视图因仅收藏或最近添加筛选为空
- **THEN** 显示相同的筛选空态标题、生效筛选标签与 `library.clear_filter` 提示

#### Scenario: 空库显示重载与设置提示

- **WHEN** 曲库没有任何曲目且没有生效筛选，本地曲目列表或分组视图为空
- **THEN** 空态显示 `no_tracks_hint`
- **AND** 下方显示 `global.reload` 重载 chip 与设置 chip

#### Scenario: 空库无过滤保持原空态

- **WHEN** 曲库没有任何曲目且没有生效筛选
- **THEN** 曲目列表与分组视图仍显示 `no_tracks_hint` 与设置提示
