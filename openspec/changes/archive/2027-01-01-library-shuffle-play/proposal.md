# Proposal: library-shuffle-play

## Why

歌单列表层与分组视图都已支持 `S` 整单 / 整组随机播放（`playlist.shuffle_play`、`library.shuffle_play_group`），本地曲库曲目列表层却只能先把播放模式切到随机再按 Enter。成熟播放器（foobar2000「Random > Play current list」、MusicBee 的 Shuffle Play）都提供一次性「随机播放当前列表」命令，不改变用户持久化的播放模式。本轮为本地曲库曲目列表新增同样的一键随机播放，复用可注入随机源与现有 `playlistPlayMsg` 播放路径，当前搜索 / 格式偏好 / 仅收藏筛选 / 排序 / 下钻的结果都会被尊重。

## What Changes

- 本地曲库曲目列表新增动作 `library.shuffle_play`（`S`）：把当前显示（过滤、排序、下钻、仅收藏筛选后）的曲目 ID 用可注入随机源做 Fisher-Yates 洗牌，将显示顺序替换为打乱后的顺序并从第一首开始播放；既有随机序列失效，光标复位到首行；可见曲目为空时无操作且不改变播放状态。
- 与单曲 Enter 播放不同，`S` 始终从头开始播放洗牌后的第一首（即使当前正在播放的曲目也在列表中）；SHALL NOT 修改曲库、歌单、统计或持久化的播放模式。
- 文档：README 普通模式键位由生成器更新、搜索过滤行说明 `S`；CHANGELOG。
- 规格：`library-browsing` 新增「本地曲库随机播放」需求；`keybinding-system` 把 `library.shuffle_play` 绑定到 `S`（本地曲库曲目列表作用域），并说明与歌单列表 / 分组作用域的 `S` 不冲突。

## Capabilities

- `library-browsing`：本地曲库可见列表整批随机播放。
- `keybinding-system`：`library.shuffle_play` 绑定 `S`。

## Non-Goals

- 不改变 `m` 播放模式切换与随机模式 `shuffleIDs` 语义。
- 不新增 CLI 旗标（`--list-tracks --sort-by` 之外的随机播放属于交互功能）。
- 不改变歌单 / 分组 `S` 的既有行为。

## Impact

- `internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/keys_tracklist_shared.go`、`internal/tui/actions_playback.go` 或 `context_local.go`、`README.md`、测试与规格。
