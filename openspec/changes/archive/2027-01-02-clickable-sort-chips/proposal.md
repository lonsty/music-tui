# 点击排序芯片切换排序

## Why

本地曲库 / 歌单曲目 / 歌单列表头部以及队列 / 最近播放 / 最常播放 / 重复曲目浮层标题现在会显示当前排序字段芯片（如 `Title ↓`），但芯片只读：用户需要记住 `o` / `O` 键才能切换。第 707–709 轮已把页脚芯片、控制栏图标与状态栏徽章变为可点击，标题芯片的点击语义缺失；补齐后保持交互一致，并让鼠标用户无需键盘即可切换排序。

## What Changes

- 新增点击目标记录：列表头部或浮层标题行中渲染的排序芯片记录其终端矩形（`frameSortHits`），左键按下执行与键盘等价的排序动作。
- 点击语义与键盘一致：
  - 无修饰点击：等价于当前作用域的 `o`（`cycle sort`：本地曲库 `library.cycle_sort`、歌单曲目 `playlist.sort`、歌单列表 `playlist.list_sort`、队列 `queue.sort`、最近播放 `replay.sort`、最常播放 `top_played.sort`、重复曲目 `duplicates.sort`、添加到歌单 `playlist.list_sort`）。
  - 右键点击：等价于 `O`（倒序切换）。
- 排序芯片在窄宽度被省略时不记录点击区域；搜索输入态不显示芯片也不可点击；芯片间空白与芯片外点击忽略；浮层打开时底层列表芯片不可点击。
- 规格增量：`keybinding-system` 新增「鼠标点击排序芯片」需求；README 鼠标行与功能说明更新；CHANGELOG 条目。

## Capabilities

- `keybinding-system`：排序芯片点击矩形、单机/右键映射、与键盘动作等价性及可点击边界。

## Non-Goals

- 不改变排序字段循环顺序、持久化设置（`*_sort_order` / `*_sort_desc`）或已有排序状态恢复规则。
- 不新增键盘快捷键；不修改帮助浮层键位表（点击不是键盘动作）。

## Impact

- `internal/tui/mouse_click.go`（`sortChipHit`、`frameSortHits` 记录与 `handleSortChipClick`、`handleLeftClick` 调用顺序）、`internal/tui/render*.go`（头部/浮层标题芯片记录）、`internal/tui/render.go`（每帧重置）、`internal/tui/state.go`/`app.go` 字段、测试、README、CHANGELOG。
