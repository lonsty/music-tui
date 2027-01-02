# Design

## 位置与布局

队列浮层标题由四段组成：标题前缀、隐藏跳过芯片（本轮前已有）、跳过数量徽章、
总时长标签；搜索芯片在末尾拼接。排序芯片插在总时长标签之后（末尾），沿用
`renderQueueTotalLabel` 的暗色样式：`  <label>`（倒序为 `  <label> ↓`）。
宽度预算与隐藏芯片相同：若 `prefixW + strWidth(chip) > innerW` 则整块省略，
保证总时长（更重要）优先。搜索模式（`overlayQueueSearch`）标题为输入框，不显示
排序芯片。

## 数据来源

- `a.queueSortOrder`（默认 `library.SortArtistAlbum`）与 `a.queueSortDesc`；
  默认排序且非倒序时不显示芯片。
- 字段标签复用 `sortOrderLabel(a.queueSortOrder)`；倒序后缀复用
  `T("sort_desc_suffix")`（`↓`），与重复曲目浮层 / 歌单列表浮层一致。
- 队列排序变化（`o`/`O`）后重绘即生效；重启恢复后同样显示。

## 功能分离

新增 `queueSortChip()` 方法返回带样式芯片（或空串），`renderQueueOverlays` 在
标题构建里调用并计入 `prefixW`。Ascii 下返回纯文本。

## 文档职责

行为契约 `openspec/specs/playback-queue/spec.md`；用户说明 README 播放队列
特性行；变更记录 CHANGELOG `[Unreleased]`。
