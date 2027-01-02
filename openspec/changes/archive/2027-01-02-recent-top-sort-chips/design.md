# Design

## 设计

新增共享辅助渲染函数 `overlaySortChip(label string, desc bool) string`：返回
`  <label>[ ↓]` 的暗色样式芯片（Ascii 纯文本），与 `windowChip` 的样式类同；
在 `recent_top_sort.go` 里增加 `recentOverlaySortChip()` 与
`topPlayedOverlaySortChip()`：

- 最近播放：当 `recentSort != recentSortRecent || recentSortDesc` 时输出
  `overlaySortChip(recentSortLabel(recentSort), recentSortDesc)`，否则 `""`。
- 最常播放：当 `tpSort != topPlayedSortCount || tpSortDesc` 时输出
  `overlaySortChip(topPlayedSortLabel(tpSort), tpSortDesc)`，否则 `""`。

（需确认默认枚举常量名；若默认为 `recentSortRecent` / `topPlayedSortCount`，以代码
实际默认值为准。）

## 标题宽度预算

标题由前缀 + 搜索芯片 + 仅收藏芯片 + 窗口芯片组成，排序芯片排在最后。为避免
芯片把标题撑出内框，仅在 `strWidth(title) + strWidth(chip) <= innerW` 时追加；
搜索、仅收藏、窗口芯片按现有顺序保持不变。窄终端下排序芯片最先被省略。

## 文档职责

行为契约 `openspec/specs/playback-history/spec.md`；README 的最近播放与播放统计
特性行；CHANGELOG `[Unreleased]`。
