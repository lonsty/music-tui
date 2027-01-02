# 在列表头部显示排序字段芯片

## Why

队列、最近播放、最常播放浮层已在标题行显示排序字段与方向芯片（如 `Title ↓`），
但用户停留时间最长的两处主列表——本地曲库列表与歌单曲目列表（共享
`renderSharedTrackList` 头部）以及歌单列表、添加到歌单浮层——仍只在排序动作
发生瞬间用 2 秒状态栏提示反馈，之后便无从得知当前排序字段与是否倒序。排序偏好
已持久化，重启后头部与用户预期不一致时没有任何可见线索。

## What Changes

- 本地曲库与歌单曲目列表头部的过滤芯片之后追加排序芯片：当前排序字段不是默认
  艺术家/专辑升序（或开启了倒序）时显示本地化字段名，倒序追加 `↓`；搜索态（输入
  框替换标题）不显示；标题行宽度不足时省略芯片而不换行、不截断其它已显示内容。
- 歌单列表层级头部与添加到歌单浮层标题在过滤芯片之后追加同样的排序芯片
  （歌单列表默认无排序字段升序不显示，仅倒序或选了字段时显示；添加到歌单浮层静止
  反转 `V` 生效时显示 `Reverse` 芯片沿用既有行为）。
- 新增共享助手 `sortFieldChip(label, desc)` 及 `localSortChip()` /
  `playlistSortChip()` / `playlistListSortChip()` / `playlistOverlaySortChip()`，
  样式与既有浮层芯片一致（Ascii 终端无 SGR 序列，中文界面用本地化标签）。
- 规格增量：`library-browsing`（本地曲库与歌单列表头部排序芯片）、
  `playlist-management`（歌单曲目层与歌单列表层头部排序芯片）。

## Capabilities

- `library-browsing`：本地曲库列表头部排序芯片。
- `playlist-management`：歌单曲目层、歌单列表层与添加到歌单浮层标题排序芯片。

## Non-Goals

- 不改变排序循环顺序、持久化键或排序结果。
- 不改变队列/最近播放/最常播放/重复曲目浮层既有芯片行为。
- 不在分组视图与全屏播放器中新增芯片。

## Impact

- `internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_playlist.go`、
  `internal/tui/render_overlays.go`、`internal/tui/context_local.go`、
  `internal/tui/context_playlist.go`、`internal/tui/tracklist_context.go`、
  `internal/tui/model.go`、`internal/tui/keys_playlist.go`、相关测试与 README/CHANGELOG。
