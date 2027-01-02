# 播放器控制栏图标可点击

## Why

迷你播放器、迷你歌词面板与全屏播放器的控制栏显示上一曲 / 播放暂停 / 下一曲 / 播放模式 / 音量 / 收藏等图标，但鼠标左键只能点击进度条，点击控制栏图标没有任何反应。成熟播放器界面的传输控制按钮均可用鼠标直接操作；终端鼠标上报已启用，进度条命中几何已有成熟模式可复用。

## What Changes

- 渲染三个播放器面板的控制栏时记录每个控制图标的终端矩形（上一曲、播放/暂停、下一曲、播放模式、音量、收藏心形）。
- 鼠标左键按下落在控制图标上时执行对应动作：上一曲、播放/暂停、下一曲、循环播放模式、静音切换、收藏切换；沿用键盘同一套动作分发路径。
- 点击控制栏图标之间的空白、控制栏以外区域、全屏歌词面板或浮层打开时的点击保持忽略。
- 规格增量：`keybinding-system` 修改「鼠标左键点击选择行」与「鼠标点击进度条跳转」的例外引用，新增「鼠标点击播放器控制栏」需求。
- README 鼠标行与 CHANGELOG 更新。

## Capabilities

- `keybinding-system`：播放器控制栏命中几何与点击分发。

## Non-Goals

- 不改变控制栏图标的绘制内容、顺序、颜色或宽度预算。
- 不新增键位，不改动键位注册表、帮助文本或 golden 输出字节。
- 不改变数据行、页脚芯片、歌词与进度条的既有点击行为。

## Impact

- `internal/tui/app.go`、`internal/tui/progress_bar.go`、`internal/tui/render.go`、`internal/tui/mouse_click.go`、`internal/tui/render_player_mini.go`、`internal/tui/render_player_full.go`、`internal/tui/render_lyrics_mini.go`、相关测试、README、CHANGELOG。
