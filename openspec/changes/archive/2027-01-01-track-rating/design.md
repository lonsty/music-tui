# Design: track-rating

## 存储

评分是曲目自身的属性，放在 `tracks.rating INTEGER NOT NULL DEFAULT 0`（迁移 v11）。选列而非独立表的原因：评分随曲目读取（`AllTracks`、`GetPlaylistTracks`、`RecentTrackEntries`、`TopPlayedTracks`）零额外查询，排序时直接取 `Track.Rating`，无需像 `plays` 那样预加载计数表。

关键点：`upsertTrackSQL` 的 `ON CONFLICT(path) DO UPDATE` **不更新** `rating`，因此增量同步重扫重新解析标签时不会把用户评分清零；新插入行使用列默认值 0。`PruneMissing` 删除曲目行时评分随之删除，不会产生孤儿数据。

截断在写入入口完成（`NormalizeRating` 限定 0..5），读取侧不需要校验。

## Store API

`SetTrackRating(id, rating) (changed bool, err error)`：读当前值，相同则不改不返回变更；`SetTrackRatings(ids, rating) (changed int, err error)`：单事务批量写并统计变化数（CLI 与搜索 / 歌单批量评分复用）；`ClearTrackRatings() (cleared int, err error)`：只更新 `rating <> 0` 的行并返回数量。

## 排序

`SortOrderRating` 追加在 `SortPlayCount` 之后（键值 `rating`）。`sortKey` 增加 `rating`，`makeSortKey` 直接取 `Track.Rating`。比较语义与 `SortPlayCount` 一致：已评分在前且星级高者优先，未评分（0）恒排最后，`desc` 只翻转已评分之间的顺序；同分回退默认艺术家 / 专辑顺序。因此 `SortTracksWithPlays*`、TUI `sortTracksByOrder` 与 CLI `sortTracksByField` 对 `rating` 无需额外参数即可生效。

TUI 评分后若当前排序为 `SortOrderRating`，调用与 `resyncPlayCountsOrder` 相同的重排流程（保持光标曲目）；因为评分就在 Track 上，无需异步加载。

## TUI 动作

`actionRate = "library.rate"`，键 `v`，绑定 scope：tracklist（本地曲目与歌单曲目共用）、group、queue / recent / top_played / duplicates / listening_stats 浮层与 info 浮层。不绑定 fullscreen：全屏的目标语义是正在播放曲目，而现有 like 目标走的是列表光标，避免误评分。

目标解析与 `likeTarget` 对齐并补充 info 浮层（`infoTarget`）。评分命令 `cmdSetRating` 在 tea.Cmd 协程写库并返回 `ratingChangedMsg{trackID, rating}`，在主 goroutine 更新 `a.tracks` 对应行、状态栏 `rating_status` 与必要的重排；不在协程里改 App 字段。

## 显示

曲目信息浮层已评分时显示 `Rating` 行，值为 `★★★☆☆` 形式（`ratingStars(n)`）；未评分不显示（与 `Added` 零值省略一致）。CLI 文本固定输出 `Rating: N/5`（未评分为 `0/5`），JSON 输出 `rating`。

## 文档职责

行为契约写入 `openspec/specs/`；用户可见说明在 README 功能表与 CLI 表；快捷键表仍由 `go generate` 从注册表生成；CHANGELOG 记录变更。
