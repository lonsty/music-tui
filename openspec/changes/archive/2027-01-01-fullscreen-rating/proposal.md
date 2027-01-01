# Fullscreen player rating

## Why

曲目评分（0–5 星）已经覆盖曲库列表、歌单、分组与各浮层，但全屏播放器（`f`）里按 `v` 无任何反应，正在播放的曲目也无法在播放界面直接看到星级。常见播放器（foobar2000、MusicBee、YouTube Music）都允许在播放界面直接给当前曲目打分并显示星级。

## What Changes

- 键位注册表在 `fullscreen` 作用域绑定 `library.rate`（`v`），作用于正在播放曲目；浮层打开时仍遵循浮层作用域（队列 / 最近等浮层以光标曲目为目标，信息浮层以信息目标为目标），无正在播放曲目时静默无操作。
- 全屏播放器在正在播放曲目评分大于 0 时，于专辑行下方显示一行 5 格星级（`ratingStars`，实心 ★ 为当前星级，空心 ☆ 补齐），评分 0 时不显示该行；直接渲染与 legacy 渲染路径保持一致。
- 全屏播放器里按 `v` 评分后立即写库、更新内存中的 `currentTrack` 与曲库行、状态栏显示本地化星级反馈，并在评分排序激活时按既有规则重排本地曲库。
- 键位注册表在 `fullscreen` 作用域同时绑定 `library.like`（`L`），作用于正在播放曲目并刷新 `isFavorite` 与收藏标记；修正 `library.like` 的分发在全屏视图下误走歌单列表整单收藏分支的问题（歌单列表分支仅在普通视图生效）。
- 键位注册表在 `fullscreen` 作用域同时绑定 `library.like`（`L`），作用于正在播放曲目并刷新 `isFavorite` 与收藏标记；修正 `library.like` 的分发在全屏视图下误走歌单列表整单收藏分支的问题（歌单列表分支仅在普通视图生效）。
- README 功能表、由 `go generate` 生成的全屏键位表与 CHANGELOG。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `keybinding-system`：曲目评分键位新增全屏播放器作用域；新增全屏收藏键位。
- `library-browsing`：评分与收藏动作目标新增全屏播放器正在播放曲目。
- `playback-control`：全屏播放器显示当前曲目星级。

## Impact

`internal/tui`（keymap、rating、render_player_full、测试）、README、CHANGELOG；不涉及存储迁移与 CLI。

## Non-Goals

- 不在全屏播放器为列表光标曲目评分。
- 不在迷你播放器 / 右侧面板新增星级行。
- 不改变 0–5 循环推进与持久化语义。
