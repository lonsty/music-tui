## MODIFIED Requirements

### Requirement: 曲库浏览层级

本地曲库 SHALL 提供 Tracks、Albums、Artists、Genres 四种浏览层级，并允许在层级间下钻与返回；触发 `library.view_tracks`、`library.view_albums`、`library.view_artists`、`library.view_genres` SHALL 分别直达对应层级；循环切换顺序 SHALL 为 Tracks → Albums → Artists → Genres → Tracks。

#### Scenario: 从专辑进入曲目

- **WHEN** 用户在 Albums 层级选中专辑并触发 `library.drill_down`
- **THEN** 显示该专辑的曲目，按曲目编号排序
- **AND** 触发 `library.back` 返回 Albums 并保持原光标位置

#### Scenario: 切换浏览层级

- **WHEN** 用户在曲库视图触发 `library.view_albums`
- **THEN** 列表按 Albums 重建，光标置于首项

#### Scenario: 从曲风进入曲目

- **WHEN** 用户在 Genres 层级选中一个曲风并触发 `library.drill_down`
- **THEN** 显示该曲风下的曲目（标题包含曲风名）
- **AND** 触发 `library.back` 返回 Genres 并保持原光标位置

#### Scenario: 旧循环键无绑定

- **WHEN** 用户在曲库视图按 `v`
- **THEN** 浏览层级不变
- **AND** `v` 不出现在任何键位提示中

## ADDED Requirements

### Requirement: 曲风分组浏览

本地曲库 SHALL 提供按曲风标签分组的 Genres 视图：曲目按清理后的曲风标签（大小写不敏感合并）分组，空曲风归入本地化的未知曲风分组；分组内容遵循当前格式偏好与仅收藏筛选。该视图 SHALL 复用分组视图的全部整组操作（下钻、播放、随机播放、入队、加入歌单、收藏切换、导出 M3U、搜索后恢复原视图），导出文件名使用曲风名。

#### Scenario: 按曲风分组

- **WHEN** 曲库含两首曲风为 `Jazz` 与 `Rock` 的曲目以及一首无曲风曲目
- **THEN** Genres 视图显示 `Jazz`、`Rock` 与未知曲风三个分组，计数分别为 1、1、1

#### Scenario: 大小写合并与整组入队

- **WHEN** 曲库含曲风分别为 `jazz` 与 `Jazz` 的两首曲目且用户在 Genres 视图对 `Jazz` 分组触发整组入队
- **THEN** 该分组计数为 2 且两首曲目按顺序追加到队列

#### Scenario: 格式偏好与仅收藏筛选作用于分组

- **WHEN** 仅收藏筛选生效且仅一首 `Jazz` 曲目已收藏
- **THEN** Genres 视图只包含计数为 1 的 `Jazz` 分组而不显示其他曲风

#### Scenario: 未知曲风分组导出名

- **WHEN** 用户对未知曲风分组触发导出 M3U
- **THEN** 导出文件名使用本地化的未知曲风标签
