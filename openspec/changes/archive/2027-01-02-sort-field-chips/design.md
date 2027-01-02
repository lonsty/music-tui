# Design

## 现状

- `renderSharedTrackList` 头部 = 标题 + 数量 + 总时长 + `filterChip`（搜索 / 仅收藏 /
  添加时间窗口）+ 右侧注解 + 折叠播放状态；默认排序时不显示任何排序信息。
- `renderPlaylistListLevel` 头部 = 图标 + 标题 + 过滤芯片（名称查询、缺失-only）。
- 添加到歌单浮层标题 = 标题 + 过滤芯片 + 排序/反转芯片（已有，但直接写在渲染函数里）。
- 排序标签：本地曲库与歌单曲目层用 `sortOrderLabel(library.SortOrder)`，歌单列表用
  `playlistListSortLabel(playlistListSortOrder)`，添加到歌单浮层用同一枚举
  `ovlSortOrder`。倒序后缀统一 `T("sort_desc_suffix")`（`↓`）。

## 方案

1. 在 `model.go` 新增：

```go
func sortFieldChip(label string, desc bool) string // 子串 "  "+label[+ " ↓"], 非 Ascii 用 subtext0
```

2. `TrackListContext` 增加 `SortChip string` 字段（由调用方每帧计算并做宽度约束，
   与 `filterChip` 一样在溢出时按整行 clip）。本地与歌单曲目上下文在构造缓存
   `cachedLocalCtx` / `cachedPlaylistCtx` 时立即捕获排序状态会陈旧，因此改为
   回调 `SortChip func() string`；每次渲染时调用：
   - Local：`localSortChip()`，裁剪到头部可用宽度；
   - Playlist tracks：`playlistSortChip()`。
   默认升序返回 ""。搜索态整块标题被输入框替换，天然不显示。
   宽度预算：`title + count + dur + filterChip + sortChip + rightAnnotation` 超过
   `innerW` 时先丢弃 `sortChip`，再按既有逻辑退化。

3. 歌单列表层级：`filterChip` 之后追加 `playlistListSortChip()`，按 `innerW` 预算省略。

4. 添加到歌单浮层：将既有内联芯片逻辑替换为 `playlistOverlaySortChip()`，输出不变
   （`V` 反转仍优先显示 `Reverse`）。

## 取舍

- 只做只读指示，不新增按键；`o`/`O` 排序循环与撤销语义保持原样。
- 芯片放在过滤芯片之后，保持「过滤 → 排序」的视觉阅读顺序。
- 与既有浮层芯片颜色（subtext0、Ascii 无样式）一致；队列浮层因历史原因使用
  overlay0 不动。

## 文档职责

行为写入 `openspec/specs/library-browsing/spec.md` 与
`openspec/specs/playlist-management/spec.md`；README 排序/歌单行补充；CHANGELOG。
