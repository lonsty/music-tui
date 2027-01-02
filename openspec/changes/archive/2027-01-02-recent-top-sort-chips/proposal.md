# 最近播放与最常播放浮层标题显示排序芯片

## Why

最近播放（`5`）与最常播放（`6`）浮层的 `o` / `O` 排序字段与方向是持久化偏好，
但标题栏只在重复曲目浮层显示排序芯片，这两个浮层仅在瞬态状态栏提示排序名；
离开提示或重启后无法从界面看出当前排序（例如最近播放按标题倒序、最常播放按
评分排序）。与上一轮队列浮层排序芯片保持一致，补齐这两个高频浮层。

## What Changes

- 最近播放 / 最常播放浮层非搜索态标题在宽度允许时追加排序芯片：字段不是默认
  （最近播放默认「最近播放」、最常播放默认「播放次数」）或倒序生效时显示本地化
  字段名（如 `Title` / `标题`、`Rating` / `评分`）并在倒序时追加 `↓` 后缀，样式
  与窗口芯片一致（暗色）；宽度不足时整块省略；Ascii 终端输出纯文本；搜索输入态
  标题保持搜索输入布局不显示。
- 复用各自的 `recentSort` / `recentSortDesc` 与 `tpSort` / `tpSortDesc` 状态及
  `recentSortLabel` / `topPlayedSortLabel` / `sort_desc_suffix`。
- 规格增量：`playback-history`（两个浮层标题排序芯片）；README 特性行、CHANGELOG
  与测试同步；不新增键位与 CLI 旗标。

## Capabilities

- `playback-history`：最近播放与最常播放浮层标题的排序状态芯片。

## Non-Goals

- 不改变排序循环顺序、持久化键或 `u` 撤销排序行为。
- 不改动重复曲目浮层、队列浮层与歌单列表浮层既有芯片。
- 不新增键位或快捷键表内容。

## Impact

- `internal/tui/render_overlays.go`、`internal/tui/recent_top_sort.go`、
  `README.md`、`CHANGELOG.md`、规格与测试。
