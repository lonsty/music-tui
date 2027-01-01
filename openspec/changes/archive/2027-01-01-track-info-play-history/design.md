# Design: track-info-play-history

## 决策

- **存储查询**：`TrackPlayHistory` 一条 `SELECT played_at FROM play_log WHERE track_id = ? AND played_at > 0 ORDER BY played_at DESC, id DESC LIMIT ?` 返回降序 `[]time.Time`；首播时间由同表 `SELECT MIN(played_at)` 或直接取 `TrackPlayHistory` 不带的单独方法 `TrackFirstPlayedAt(trackID) (time.Time, error)`（后者可一次查询 `SELECT MIN(played_at), MAX(played_at), COUNT(*)`，但 MAX 与 `track_stats.last_played_at` 一致，首播用 MIN 即可）。
- **一次查询**：新增 `TrackPlaySummary(trackID string, limit int) (PlayHistorySummary, error)`，结构 `{First time.Time; Recent []time.Time}`，内部两条轻量查询；`TrackPlayHistory` 单独保留给测试与调用方，避免为 TUI 一个场景耦合。
- **TUI 加载**：`trackStatsLoadedMsg` 扩展带 `history store.PlayHistorySummary`，由 `cmdLoadTrackStats` 一并查询；`infoStatsHistory` 存在 `a.infoStats` 同级字段，按 `infoStatsTrackID` 校验新鲜度。
- **渲染**：`Recent plays` 每行一条（倒序），最多 5 条，格式复用 `formatInfoTimestamp`；`First played` 复用相对 + 绝对组合格式（与 `Last played` 一致）；无数据时不显示对应行，保持既有 golden 兼容（测试夹具无历史时渲染输出不变）。
- **CLI**：`runTrackInfo` 与 `runTrackInfoJSON` 共用 `st.TrackPlaySummary(t.ID, 5)`；文本在 `Play count`/`Last played` 后追加 `First played` 与逐行 `Recent play` 或单行逗号分隔；JSON 新字段放在 `last_played_at` 之后。

## 备选方案

- 前端读 `play_history` 而不是 `play_log`：`play_history` 每曲只有一条（去重置顶），无法给出多次播放记录；`play_log` 是完整历史。采纳 `play_log`。
- 把记录数截断在前端：统一由 store limit 参数控制，测试更直接。

## 文档职责

用户文档 `README.md` 播放统计行；行为契约 `openspec/specs/library-browsing/spec.md` 与 `playback-history/spec.md`。
