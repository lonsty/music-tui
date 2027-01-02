# Tasks

- [x] 在 `App` 新增页脚芯片待处理/帧命中状态并在每帧渲染入口重置；实现 `renderFooterChips` 的芯片跨度记录与 `renderScrollableOverlayLazy` 的绝对矩形换算。
- [x] 在 `handleLeftClick` 接入页脚芯片命中分发（仅显示芯片归一化 + 与键盘一致的 `globalAction`/`dispatchAction`）。
- [x] 新增测试：队列移动/移除/关闭芯片、最近播放移除芯片、设置编辑芯片、帮助关闭芯片、搜索输入取消芯片、空白与分隔线点击忽略、裁剪与 Ascii 终端；更新既有页脚点击忽略测试。
- [x] 更新 README 鼠标行与 CHANGELOG；全套门禁（gofmt / build / vet / test / race / golangci-lint）与 `openspec validate`，归档。
