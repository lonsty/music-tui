# 队列浮层标题显示当前排序字段与方向芯片

## Why

队列浮层按 `o` / `O` 切换排序字段与倒序时，只有瞬态状态栏提示，排序状态不会
显示在标题栏；用户离开提示后无法从界面看出队列已按标题倒序或按播放次数排序，
而重复曲目浮层与歌单列表浮层已有排序芯片。队列排序字段与方向又是持久化偏好，
重启后更能体现标题提示的必要性。

## What Changes

- 队列浮层非搜索态标题在宽度允许时追加排序芯片：排序字段不是默认（艺术家/专辑）
  或倒序生效时显示本地化字段名（如 `Title` / `标题`、`Plays` / `播放次数`），
  倒序时追加 `↓` 后缀（沿用 `sort_desc_suffix`），样式与隐藏计数芯片一致（暗色），
  宽度不足时整块省略；Ascii 终端输出纯文本；搜索态标题保持搜索输入布局不变。
- 字段与方向使用队列浮层自己的 `queue_sort_order` / `queue_sort_desc` 状态
  （与 `o` / `O` 及持久化一致），使用现有 `sortOrderLabel` 与 `sort_desc_suffix`。
- 规格增量：`playback-queue`（队列浮层标题排序芯片）；README 队列特性行、
  CHANGELOG 与测试同步；不新增键位，不修改快捷键表。

## Capabilities

- `playback-queue`：队列浮层标题栏排序状态芯片。

## Non-Goals

- 不修改队列排序算法、排序预设循环顺序或持久化键。
- 不改变隐藏跳过芯片/跳过计数徽章/总时长标签的既有显示逻辑与顺序。
- 不新增排序相关的快捷键或 CLI 旗标。

## Impact

- `internal/tui/render_overlays.go`、`internal/tui/i18n.go`（如需新增分隔文案）、
  `README.md`、`CHANGELOG.md`、规格与测试。
