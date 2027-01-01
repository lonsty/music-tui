## 决策

- **共享保存命令**：新增 `cmdSaveTracksPlaylist(defaultName string, tracks []library.Track) tea.Cmd` 复用 `queueSavedMsg`：过滤空 ID 与不存在曲目后调用 `store.CreatePlaylistFromTrackIDs(defaultName, ids)`（内部已去重、重名加后缀、避免保留名 Favorites）。文件名/歌单名使用与 `w` 导出相同的本地化标题键（`recent_title` / `top_played_title` / `duplicates_title` / `listening_title`）。
- **键位**：四浮层内 `s` 均未占用（已用 `w`/`W` 导出），绑定为单一 ActionID，scope 仅对应浮层；队列浮层 `queue.save_playlist` 不变。
- **空态**：可见曲目为 0 时不创建歌单，状态栏显示现有空态文案（`recent_empty` / `top_played_empty` / `duplicates_empty` / 收听统计无行时 `listening_title` 空态文案）；重复曲目浮层使用已排序/过滤后的最佳成员列表 `duplicatesBestTracks()`。
- **收听统计**：使用 `store.ListeningStatsTracks(a.listeningStatsVisibleRows(), a.lsTracks, a.lsQuery)` 与 `w` 导出一致，按播放次数降序；组行时保存该组曲目（`listeningStatsGroupTracks`）。

## 备选方案

- 每个浮层各自实现保存：重复逻辑多且重名规则容易漂移；不采纳，统一走共享命令。
