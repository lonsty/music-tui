## Why

播放队列浮层已支持 `s` 把当前可见条目另存为新歌单，但最近播放（`5`）、最常播放（`6`）、重复曲目（`7`）与收听统计（`8`）浮层只能导出 M3U 文件，无法把当前过滤/排序/时间窗口后的可见曲目直接保存成持久化歌单。成熟音乐库应用（foobar2000、MusicBee、Apple Music）普遍允许把智能列表/历史视图另存为歌单。这些浮层的可见曲目顺序已确定，复用队列的另存流程即可。

## What Changes

- 新增 ActionID 并在对应浮层 scope 绑定 `s`（与队列浮层一致）：
  - `replay.save_playlist`（最近播放浮层）
  - `top_played.save_playlist`（最常播放浮层）
  - `duplicates.save_playlist`（重复曲目浮层，保存排序后首行组的最佳成员）
  - `listening_stats.save_playlist`（收听统计浮层，逐行保存可见收听曲目）
- 按 `s` SHALL 把当前可见（受搜索过滤、时间窗口、排序影响）的曲目按显示顺序保存为新歌单：默认名称本地化为 `Recently played` / `Most played` / `Duplicates` / `Listening stats`，重名自动追加数字后缀；跳过不在曲库的曲目并去重；可见曲目为空时提示本地化空态文案且不创建歌单；成功后状态栏提示 `Saved N tracks to <名称>`。
- 文档：README 各浮层功能行与键位表（生成）更新；CHANGELOG。

## Capabilities

- `playback-history`：最近播放 / 最常播放 / 重复曲目 / 收听统计浮层另存为歌单。
- `playback-queue`：队列浮层另存为歌单的共享语义保持不变（仅复用）。
- `keybinding-system`：四个新 ActionID 与 `s` 键位。

## Non-Goals

- 不新增覆盖/追加到已有歌单的选项；不改变 `w` M3U 导出行为；不改变队列浮层 `s` 的名称默认值。

## Impact

- `internal/tui/keymap.go`、`i18n.go`、`recent.go`、`top_played.go`、`duplicates.go`、`listening_stats.go`、`queue.go`（共享保存辅助）、README、测试。
