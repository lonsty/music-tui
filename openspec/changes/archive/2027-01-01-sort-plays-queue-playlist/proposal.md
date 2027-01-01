# Proposal: sort-plays-queue-playlist

## Why

上一轮为共享排序链路（本地曲库、CLI `--sort-by`）新增了 `plays`（累计播放次数）排序，但队列浮层（`o`/`O`）与歌单曲目层（`o`/`O`）仍调用不带计数 map 的 `library.SortTracks` / `SortTracksDesc`，循环到 `plays` 时所有曲目被视为未播放而退化为默认顺序。两处浮层的排序字段循环已自动包含新字段，因此形成「可选但不生效」的断层。本轮让队列浮层与歌单曲目层的 `plays` 排序真正读取累计播放次数，并修复清除/修改统计后缓存过期的问题。

## What Changes

- 队列浮层 `queue.sort` / `queue.sort_desc` 与歌单曲目层 `playlist.sort` / `playlist.sort_desc` 在排序字段为 `plays` 时使用 `a.playCounts`：新增共享辅助 `sortLocalTracks` 风格函数 `sortTracksByOrder(tracks, order, desc, plays)`；切到 `plays` 时异步加载计数并重排（与本地曲库一致）。
- 统计变更同步：记录播放（`playCountsDirtyMsg`）已触发加载；清除累计统计（`cmdClearPlayStats`）、移除单曲统计（`cmdRemovePlayStats`）、恢复统计（`cmdRestorePlayStats`）完成后也发送 `playCountsDirtyMsg`，在 `plays` 排序或加权随机模式下刷新计数并重排当前列表（队列/歌单曲目只在显示时排序，刷新缓存即可）。
- 测试：队列浮层与歌单曲目层按 `plays` 排序（含倒序、未播放末尾、加载计数命令）、统计清除后缓存失效。
- 文档：README 排序行与播放队列/歌单行说明队列与歌单曲目层同样支持播放次数排序；CHANGELOG。
- 规格：`playback-queue` 队列排序需求补充 `plays` 语义；`playlist-management` 歌单曲目排序补充 `plays` 语义与缺失值回退。

## Capabilities

- `playback-queue`：队列浮层按播放次数排序。
- `playlist-management`：歌单曲目按播放次数排序。

## Non-Goals

- 不新增键位；不改变 `plays` 的排序定义（最常播放在前、未播放最后、倒序未播放仍最后）。
- 不持久化队列/歌单的排序字段选择（沿用现有会话内状态）。
- 不改变加权随机权重。

## Impact

- `internal/tui/sort_order.go`（共享辅助）、`internal/tui/queue.go`、`internal/tui/context_playlist.go`、`internal/tui/top_played.go`、`internal/tui/update.go`、`README.md`、测试与规格。
