## 决策

- **查询**：单条 SQL `SELECT p.name FROM playlists p JOIN playlist_tracks pt ON pt.playlist_id = p.id WHERE pt.track_id = ? ORDER BY CASE WHEN p.id = 'favorites' THEN 0 ELSE 1 END, p.position ASC, p.created_at ASC, p.rowid ASC`，与 `GetPlaylists` 排序口径一致（Favorites 固定在前，其余按位置）。返回 `[]string`（无记录为 nil）。
- **TUI 加载**：`trackStatsLoadedMsg` 增加 `playlists []string`；`cmdLoadTrackStats` 与统计一并查询（失败静默忽略）。`state` 增加 `infoStatsPlaylists`。渲染使用现有 `row(T("label_playlists"), strings.Join(names, ", "))`，空则省略。i18n：EN `Playlists` / ZH `所属歌单`。
- **CLI**：文本行 `Playlists: ` 始终输出（与 `Last played:` 空值风格一致）；JSON `Playlists []string` 使用 `make([]string, 0)` 保证 `[]`。

## 风险

- golden 不涉及曲目信息加载数据，`info` golden 渲染 `infoStatsTrackID` 为空不会出现新行，无需更新。
