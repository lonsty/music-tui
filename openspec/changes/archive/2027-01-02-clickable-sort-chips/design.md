# Design

## 现状

- 排序芯片由 `sortFieldChip(label, desc)`（`recent_top_sort.go`）渲染为 `"  " + label [+ " ↓"]`（Ascii 无 SGR，其余样式 `subtext0`）；各列表/浮层分别拼接：
  - 本地曲库与歌单曲目共享头部 `renderSharedTrackList`（`render_tracklist_shared.go` 中 `ctx.SortChip`，仅在宽度允许时追加到 `filterChip`）。
  - 歌单列表头部 `renderPlaylistListLevel`（`render_tab_playlist.go`）。
  - 队列浮层标题 `renderQueueOverlay`（`queueSortChip` 追加到 `queueTitle`）。
  - 最近播放 / 最常播放浮层标题 `recentOverlaySortChip` / `topPlayedOverlaySortChip`。
  - 重复曲目浮层标题 `duplicatesSortLabel`（`  <label>[ ↓]`，样式 `subtext0` bold）。
  - 添加到歌单浮层标题 `playlistOverlaySortChip`（含 `V` 反转芯片）。
- 左键点击已按优先级处理：进度条 → 控制栏 →（无浮层时）标签栏 / 迷你歌词 →（浮层）页脚芯片 /（无浮层）状态栏徽章 → 数据行命中区 `frameHit`。
- 键盘排序动作：`actionCycleSort`（`o`）、`actionSortDesc`（`O`），各作用于当前作用域：`dispatchAction` 按顶层作用域分派（队列 `handleQueueAction`、最近 `handleRecentAction`、最常播放 `handleTopPlayedAction`、重复 `handleDuplicatesAction`、歌单列表 `handlePlaylistListAction`、曲库/歌单曲目/添加浮层 `handleSharedTrackListAction`）。
- 每帧在 `renderUnclippedWidthSafe()` 重置所有 `frame*` 几何字段。

## 方案

1. **记录类型**：`sortChipHit{action ActionID, x0, x1, y int}`；`App` 增加 `frameSortHits []sortChipHit` 与构建期 `sortChipRel{used bool, x0, x1, y int}`（面板相对坐标，由头部渲染函数在已知列偏移处记录）。每帧重置 `frameSortHits = frameSortHits[:0]`。
2. **记录点**：
   - `renderSharedTrackList` / `renderPlaylistListLevel`：在拼接排序芯片时以已知前缀宽度得到相对列 `x0 = prefixW+2`（`sortFieldChip` 自带两个前导空格），`x1 = x0 + strWidth(chip) - 2`；`y` 为标题行终端行（面板顶 `topPad+tabBarH` + 边框 1 = `topPad+tabBarH+1`）。记录仅在该芯片实际渲染（宽度足够且非搜索态）时发生。点击动作：本地曲库 `actionCycleSort`；歌单曲目 `actionPlaylistSort`？实际键盘 `o` 在歌单曲目层映射到 `actionPlaylistSort`；歌单列表 `actionPlaylistListSort`。
   - 浮层：`renderScrollableOverlayLazy` 已知 `left = (a.W-boxW)/2`、`top` 与标题行号；新增 `titleChipRel` 由各浮层标题构建函数在渲染排序芯片时记录相对列（相对标题行起点），在 `renderScrollableOverlayLazy` 直接路径中换算成终端坐标（与页脚芯片 `attachFooterRowHits` 相同几何，裁剪到可见行宽）。队列 `actionQueueSort`、最近 `actionReplaySort`、最常播放 `actionTopPlayedSort`、重复 `actionDuplicatesSort`、添加到歌单 `actionPlaylistListSort`。
3. **点击处理**：`handleSortChipClick(x, y, primary bool)` 匹配 `frameSortHits`：左键按下（`primary=true`）运行 `frameSortHits.action`；右键（`handleMouse` 的 `tea.MouseButtonRight`，`primary=false`）运行 `sortChipDescAction(action)` 映射出的倒序动作（`actionCycleSort→actionCycleSortDesc`、`actionPlaylistSort→actionPlaylistSortDesc`、`actionQueueSort→actionQueueSortDesc`、`actionReplaySort→actionReplaySortDesc`、`actionTopPlayedSort→actionTopPlayedSortDesc`、`actionDuplicatesSort→actionDuplicatesSortDesc`、`actionPlaylistListSort→actionPlaylistListSortDesc`），映射缺失时保持原动作。动作经 `globalAction` 后按顶层作用域走与键盘相同的 `dispatchAction`，保证状态与持久化一致。处理顺序：`handleLeftClick` 在页脚/状态栏芯片与数据行 `frameHit` 之前调用；右键在 `handleMouse` 中先尝试命中排序芯片，未命中保持忽略。
4. **边界**：芯片被宽度省略或裁剪到不可见则不记录；点击芯片外、分隔线、标题文字本身无效；搜索态不显示排序芯片；浮层打开时底层列表排序芯片不记录（列表不渲染）。
5. **测试**：本地曲库/歌单曲目/歌单列表头部点击排序并持久化；队列/最近/最常/重复浮层点击排序；右键倒序；窄宽度芯片省略后点击无效；搜索态无效；点击标题文字或空白无效；Ascii 配置下仍生效。

## 取舍

- 右键作为倒序：避免依赖修饰键检测（Bubble Tea 左键 `Alt`/`Shift` 状态在部分终端不可靠），与右键在其余场景被忽略不冲突。
- 不把芯片变成 `❮❯` 形式，保持现有视觉与 golden 快照不变。
- 记录复用渲染时已有宽度变量，不额外测量字符串。
