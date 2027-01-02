# 添加到歌单浮层渲染快路径与去重哈希的显示文本快路径（无行为变化性能优化）

## Why

1. 添加到歌单浮层（`a`）每帧渲染都要经过 `ovlPlaylistAt(i)` / `ovlPlaylistIndexOf`
   取显示行。排序字段为默认 `name` 或者关闭排序时，`ovlPlaylistDisplayOrder`
   每取一行都重新分配 `[]int` 索引切片，并且 `ovlPlaylistIndexOf` 在
   非过滤路径上每次调用都要重算整张显示顺序表，行渲染是 `O(行数 × 歌单数)`，
   并产生 `O(歌单数)` 的堆分配；`sortPlaylistSlice` 还会拷贝整份歌单切片。
   基准 `BenchmarkRenderAddToPlaylistOverlay/playlists=10000` 约 0.47–0.72 ms、
   ~1.65 MB/op、56 allocs。CPU 剖析显示 37% 时间在 `ovlPlaylistDisplayOrder`
   与随之而来的 GC 扫描中。
2. `dedupHash`（无损优先去重 `losslessFirstIndices`）对每条曲目调用
   `DisplayArtist()` / `DisplayTitle()` → `SanitizeDisplayText` 逐字节扫描，
   即使曲目字段本来就是干净的 ASCII 文本也要扫三遍；`applyFormatPreference`
   （按值版本）仍对每条曲目调用 `library.QualityOf(t.Format())`（已大写的
   `FileFormat` 仍走 `strings.ToUpper` + map 查询）。
   `hashFolded` 每个字符串先扫描一遍判断是否为 ASCII 再扫描一遍哈希，同样是
   两次遍历。`BenchmarkApplyFilter10K/LosslessFirst` ~1.46 ms。

## What Changes

- `internal/tui/keys_playlist.go`、`internal/tui/state.go`、`internal/tui/update.go`：
  - `OverlayState` 增加显示顺序缓存（`ovlOrderCache []int` + 缓存键
    `ovlOrderKey`：`ovlPlaylists` 首元素指针、长度、排序字段、desc、rev）；
    `ovlPlaylistDisplayOrderView()` 键未变时直接返回缓存，否则原地重建；
    `ovlPlaylistDisplayOrder()` 保留返回拷贝的既有语义。
  - `ovlPlaylistIndexOf` / `ovlPlaylistAt` 非过滤路径查缓存（零分配）；
    过滤激活时 `ovlPlFiltered` 行为不变。
  - `sortPlaylistSlice` 与缓存排序共用 `playlistSortLess` 比较器（按索引稳定
    排序，不再拷贝歌单切片）。
  - `ovlPlaylists` / `a.playlists` 被替换、歌单曲目数更新、排序切换等处调用
    `invalidateOvlPlaylistDisplayOrder()`。
- `internal/tui/actions_filter.go`：
  - 新增 `dedupTextPart(s string) string`：可打印、首尾无空格的 ASCII 串直接
    返回原串，否则调用 `SanitizeDisplayText(s)`；`dedupHash` 与
    `formatDedupKey` 改用它读取 artist/title。
  - `hashFolded` 改为单趟扫描（遇到非 ASCII 字节才对该串回退
    `strings.ToLower` 重算）。
  - `applyFormatPreference` 无损优先分支改用 `trackFormatQuality`。
- 规格：纯实现优化、无行为变化（`skip_specs: true`）。

### Non-Goals

- 不改变添加歌单浮层的排序规则、过滤语义、持久化设置或界面输出。
- 不改变去重身份、格式质量表或任何行为契约。
- 不修改版本号。

## Capabilities

无新能力；`playlist-management`、`library-browsing` 行为契约不变。

## Impact

- `internal/tui/keys_playlist.go`、`internal/tui/actions_filter.go`
- `internal/tui/add_to_playlist_order_cache_test.go`、`internal/tui/quality_test.go`
- `CHANGELOG.md`
