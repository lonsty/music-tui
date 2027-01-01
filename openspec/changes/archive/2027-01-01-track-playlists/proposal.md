## Why

用户常想知道一首曲目出现在哪些歌单里（例如把当前播放曲目加入另一个歌单前确认它是否已在某个合集）。目前曲目信息浮层（`i`）与 `--track-info[-json]` 只展示标签、音频属性与播放统计，需要逐个人工打开歌单核对。数据已在 `playlist_tracks` 中，新增查询零存储成本。

## What Changes

- `store` 新增 `PlaylistsForTrack(trackID string) ([]string, error)`：按歌单顺序返回包含该曲目的歌单名称（内置收藏 `Favorites` 若包含该曲目则列在首位，与歌单列表顺序一致）；未知曲目或无歌单返回空切片。
- TUI 曲目信息浮层（`i`）在统计行之后新增 `Playlists` 行：列出包含该曲目的歌单名（逗号分隔，按歌单顺序），没有时省略该行；数据与播放统计一起异步加载。
- CLI `--track-info` 文本在 `Recent plays` 后追加 `Playlists: <名称, ...>`（无则为空值），`--track-info-json` 增加 `playlists` 字符串数组（无歌单时为 `[]`）。
- README 与 CHANGELOG 更新。

## Capabilities

- `library-browsing`：曲目信息浮层展示包含该曲目的歌单。
- `cli-launcher`：`--track-info` 与 `--track-info-json` 输出歌单归属。

## Impact

- `internal/store/playlist.go`、`internal/tui/recent.go`、`model.go`、`state.go`、`update.go`、`render_overlays.go`、`i18n.go`、`cmd/music-tui/cli_library.go`、测试、`README.md`。
