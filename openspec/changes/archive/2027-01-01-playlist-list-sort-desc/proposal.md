# Proposal: playlist-list-sort-desc

## Why

本地曲库、队列浮层与歌单曲目层都支持用 `O` 反转当前排序字段的方向，歌单列表层（Playlist 列表）的 `o` 循环排序（名称 / 曲目数 / 时长 / 添加时间）却只能从「默认」顺序单向循环，无法选择例如「曲目数从少到多」或「名称倒序」。命令行 `--sort-playlists` 已有 `--sort-desc`，但 TUI 歌单列表没有对应操作，且排序循环在 `o` 从添加时间继续时直接回到默认起点再重新开始字段序列，无法保持或反转上次字段。成熟音乐播放器（foobar2000、MusicBee）的列表排序均可在升降序间切换。

## What Changes

- TUI 歌单列表层新增 `playlist.list_sort_desc`（`O`）动作：对当前已排序字段反转比较方向并重排非收藏歌单、持久化顺序、保持光标歌单与 5 秒撤销快照；未选过排序字段时先按名称倒序排序；状态栏显示 `Sort order: desc` 语义的本地化提示（复用 `sort_desc` 提示）。
- 歌单列表排序字段循环新增「默认」为可回到的起点之后保持既有顺序，`sortPlaylistList` 与 `reverse`/`sort-desc` 共享同一排序比较器（抽出 `sortPlaylistSlice` 纯函数，字段 + 方向），以便 TUI 与 CLI `--sort-playlists` 行为一致。
- 命令行 `--sort-playlists --sort-by` 排序语义不变（已有 `--sort-desc`）；仅抽出共享比较器避免重复实现，帮助文本不变。
- 文档：README 歌单与收藏行/id 表由生成器更新（`O` 新绑定）+ 功能行说明；CHANGELOG。
- 规格：`playlist-management` 歌单列表排序需求补充 `O` 倒序；`keybinding-system` 把 `playlist.list_sort_desc` 绑定到 `O`（歌单列表作用域）并说明其他作用域不受影响。

## Capabilities

- `playlist-management`：歌单列表排序（MODIFIED）增加倒序切换与持久化。
- `keybinding-system`：歌单列表排序倒序键位（ADDED）。

## Non-Goals

- 不改变树/歌单曲目层的 `O`（`playlist.sort_desc` 已有）。
- 不新增字段；不改变 `--sort-playlists` 的 CLI 参数集合。
- 歌单列表的排序选择仍是会话内状态，不新增持久化设置键。

## Impact

- `internal/tui/keymap.go`、`internal/tui/keymap_display.go`、`internal/tui/keys_playlist.go`、`internal/tui/state.go`、`internal/tui/i18n.go`、`cmd/music-tui/cli_common.go`、`README.md`、测试与规格。
