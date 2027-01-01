## ADDED Requirements

### Requirement: 歌单列表复制歌单名称

歌单列表层级中按 `Ctrl+Y`（`playlist.copy_name`）SHALL 通过 OSC 52 把当前
选中歌单的名称（收藏歌单为 `Favorites`）写入终端剪贴板，状态栏显示
`已复制歌单：<名称>`（英文 `Copied playlist: <名称>`）；写入失败时 SHALL 显示
复制失败提示。原有 `y` 复制歌单（duplicate）行为 MUST 保持不变。

#### Scenario: 复制选中歌单名称
- **WHEN** 歌单列表光标位于名为 `Jazz` 的歌单上并按 `Ctrl+Y`
- **THEN** 终端剪贴板收到 `Jazz` 且状态栏显示 `已复制歌单：Jazz`
