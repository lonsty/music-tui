# Tasks

- [x] 新增控制栏跨度表与 `controlBarRel` / `frameControls` 状态；三个播放器 builder 调用 `setControlBar`，`commitControlBar` 换算终端矩形，每帧入口重置。
- [x] `handleLeftClick` 接入控制栏命中并复用 `globalAction` 分发。
- [x] 新增测试：迷你播放器、迷你歌词、全屏播放器各控制图标点击；空白与越界点击忽略；Ascii 终端与窄宽度不越界。
- [x] 更新 README 鼠标行与 CHANGELOG；全套门禁与 `openspec validate`，归档。
