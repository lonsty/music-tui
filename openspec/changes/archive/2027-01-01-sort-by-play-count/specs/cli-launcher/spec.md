## ADDED Requirements

### Requirement: 命令行播放次数排序字段

命令行所有接受 `--sort-by` 的一次性排序与导出模式 SHALL 额外接受字段 `plays`（`--sort-playlist`、`--sort-queue`、`--list-tracks`、`--search`、`--playlist-tracks`、`--queue-tracks`、`--export-playlist`、`--export-queue`、`--list-favorites` 等）：曲目按累计播放次数从多到少排序，从未播放的曲目排在最后，次数相同回退默认艺术家 / 专辑顺序；配合 `--sort-desc` 时已播放曲目按次数从少到多排序、从未播放的曲目仍排在最后。帮助文本 SHALL 列出 `plays`；统计读取失败时输出可读错误并以 1 退出。

#### Scenario: 按播放次数排序歌单

- **WHEN** 歌单 Road 含播放 3 次的 A 与从未播放的 B，用户运行 `music-tui --sort-playlist Road --sort-by plays`
- **THEN** 歌单曲目重排为 A、B 并打印 `Sorted 2 tracks in Road by plays`

#### Scenario: 搜索列表按播放次数排序

- **WHEN** 曲库含播放 4 次的 A、播放 1 次的 B，用户运行 `music-tui --list-tracks --sort-by plays --sort-desc`
- **THEN** 输出顺序为 B、A
