## MODIFIED Requirements

### Requirement: 歌单曲目仅收藏筛选

歌单曲目层级 SHALL 提供独立的仅收藏筛选：按 `F`（`library.only_favorites`）开启后只显示当前歌单中已在收藏歌单内的曲目，标题显示 `Favorites only` 标签并给出 `Favorites only: on/off` 瞬态状态，再次按 `F` 恢复完整歌单。该筛选 SHALL NOT 读写 `favorites_only` 设置或影响本地曲库视图，SHALL 与歌单搜索组合生效；收藏集合加载或收藏变更后 SHALL 重算筛选，筛选可见时 `Esc` SHALL 先清除筛选（查询与仅收藏一并清除）。筛选状态 SHALL 持久化到独立设置键 `playlist_favorites_only`（`1` 开 / `0` 关，缺失或非法值回退关），每次按 `F` 切换、按 `Esc` 清除或过滤器级联清除时写回；重启后恢复为开启状态，打开任意歌单曲目层级时沿用已保存的状态而不是重置为关，离开歌单曲目层级或打开另一歌单 SHALL NOT 清除该筛选。

#### Scenario: 歌单曲目仅收藏筛选

- **WHEN** 歌单含 t1、t2 且收藏歌单仅含 t1，用户在歌单曲目层级按 `F`
- **THEN** 歌单只显示 t1，标题显示 `Favorites only` 标签，状态显示 `Favorites only: on`，`favorites_only` 设置不变
- **WHEN** 用户在该状态下按 `Esc`
- **THEN** 仅收藏筛选关闭、恢复显示 t1 与 t2、设置 `playlist_favorites_only` 为 `0`，并停留在歌单曲目层级

#### Scenario: 歌单仅收藏与搜索组合

- **WHEN** 用户在歌单曲目层级开启仅收藏筛选后按 `/` 输入查询
- **THEN** 列表只显示同时匹配查询且已收藏的歌单曲目
- **WHEN** 取消收藏当前列表中某首曲目
- **THEN** 该曲目从仅收藏筛选结果中移除

#### Scenario: 离开或切换歌单清除

- **WHEN** 用户在歌单仅收藏筛选生效时返回歌单列表或打开另一歌单
- **THEN** 该筛选被清除，歌单恢复显示完整曲目

#### Scenario: 重启后保持歌单仅收藏筛选

- **WHEN** 用户在歌单曲目层级开启仅收藏筛选（`playlist_favorites_only` 为 `1`）后退出并重新启动
- **THEN** 打开歌单曲目层级时仍只显示已收藏曲目且标题显示 `Favorites only` 标签
- **WHEN** 用户按 `Esc` 清除仅收藏筛选后再次重启
- **THEN** 设置写回 `0`，重启后打开歌单显示完整曲目

#### Scenario: 打开另一歌单沿用筛选且与本地库设置独立

- **WHEN** 歌单仅收藏筛选开启且本地库 `favorites_only` 为 `0`，用户返回歌单列表并打开另一歌单
- **THEN** 另一歌单曲目层级仍只显示已收藏曲目，`playlist_favorites_only` 保持 `1` 而 `favorites_only` 保持 `0`
