# Design

## 现状与剖析

- `BenchmarkRenderAddToPlaylistOverlay/playlists=10000` 约 0.47–0.72 ms、
  ~1.65 MB/op、56 allocs。CPU profile：`ovlPlaylistDisplayOrder` cum 37.8%，
  `runtime` GC/扫描占 40%+。
- 根因：`renderAddToPlaylistOverlay` 的 `rowAt(i)` 每行调用
  `ovlPlaylistAt(i)` → `ovlPlaylistIndexOf(i)`；当 `ovlPlFiltered == nil` 时
  每次都调用 `ovlPlaylistDisplayOrder()` 分配 `n` 个 int 并（排序模式下）拷贝
  整个 `ovlPlaylists` 再 `sortPlaylistSlice`。可见行只有 ~25 行，但每行都做
  O(n log n) 排序 + 分配。
- 过滤激活时 `ovlPlFiltered` 已经是缓存的显示位置表，无此问题。

## 方案

1. 在 App 上缓存显示顺序（`ovlOrderCache []int` 与失效键
   `ovlOrderCacheKey`：playlists 切片头指针、长度、排序字段、desc、rev）。
   - `ovlPlaylistOrder()` 返回缓存切片（只读）；失效时重建。
   - `ovlPlaylistIndexOf(pos)` 非过滤路径改为查 `ovlPlaylistOrder()`。
   - `ovlPlaylistDisplayOrder()` 保留原签名（返回副本，供既有调用方安全修改），
     内部复用 `ovlPlaylistOrderInto`。
   - 缓存失效键用 `len(a.ovlPlaylists)` + `&a.ovlPlaylists[0]`（为空时 0）
     以及 sort/desc/rev；`ovlPlaylists` 在测试中被直接改写元素内容（如补
     MissingCount）但排序键只在开启相应排序时读取；测试里改排序字段后键变化。
     为稳妥起见，缓存键同时包含 `a.ovlPlaylists` 的 data 指针，若调用方
     `append` 触发扩容或重新赋值则自动失效；原地修改元素的稳定排序字段属于
     测试直接注入状态，生产路径排序只在 `ovlPlaylists` 重新加载或排序键变化时
     发生——已在代码注释说明。
2. `dedupHash`：`DisplayArtist()`/`DisplayTitle()` 仅做 `SanitizeDisplayText`；
   `dedupTextPart` 对纯可打印 ASCII 且首尾非空格串直接返回原串，避免三次
   逐字节扫描；非 ASCII/含控制字符仍回退 `SanitizeDisplayText`，结果一致。
3. `applyFormatPreference` 无损优先分支用 `trackFormatQuality`（上一轮已与
   `library.QualityOf` 对齐并有单测）。

## 实测（本机，`-count=3`，波动约 ±15%）

| 基准 | 前 | 后 | 变化 |
|---|---|---|---|
| `BenchmarkRenderAddToPlaylistOverlay/playlists=10000` | ~0.62–0.72 ms、~1.65 MB、56 allocs | ~0.063 ms、~14 KB、36 allocs | 约 −90% 时间、−99% 内存、−20 allocs |
| `BenchmarkRenderAddToPlaylistOverlay/playlists=10` | ~39–41 µs、~11.7 KB、34 allocs | ~39–41 µs、~11.0 KB、24 allocs | 时间持平，−10 allocs |
| `BenchmarkApplyFilter10K/LosslessFirst` | ~1.46–1.56 ms | ~1.29–1.36 ms | 约 −12% |

说明：小列表的渲染时间主要被输入框与边框渲染占据，缓存改动只减少分配。
`hashFolded` 单趟实现、`dedupTextPart` 与 `applyFormatPreference` 的
`trackFormatQuality` 是 LosslessFirst 的收益来源。

## 取舍

- 不改变任何导出的行为：顺序列表接口保留副本返回，缓存只读。
- 缓存只在渲染/查询路径使用，不改变持久化结构。

## 文档职责

`skip_specs: true`；`CHANGELOG.md` `[Unreleased] ### Changed` 添加一条。
