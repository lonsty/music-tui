# Design

## 现状

- `renderSharedTrackList` 空结果分支：
  - `searchQuery != ""` 且显示搜索栏 → `no_search_results` + `search_clear_hint`
    + `library.clear_filter` chip；
  - 否则 → `ctx.EmptyMsg`（歌单为 `playlist_tracks_empty`，本地为
    `no_tracks_hint`）+ `ctx.EmptyHints`（本地 `, Settings`；歌单 `a` 添加曲目）。
- 本地过滤状态：`a.favoritesOnly`、`a.addedWindowDays`（仅本地上下文）；
  歌单曲目过滤状态：`a.plFavoritesOnly`、`a.plSearchQuery`。
- 分组视图 `renderGroupList` 空列表只画 `no_tracks_hint`。

## 方案

1. 过滤器（`internal/tui/render_tracklist_shared.go`）：
   ```go
   filteredEmpty := false
   var filterLabels []string
   if ctx.ShowFavoritesChip && a.favoritesFilterActive() {
       filterLabels = append(filterLabels, T("favorites_only_chip"))
   }
   if ctx.ShowAddedWindowChip && a.addedWindowDays > 0 {
       filterLabels = append(filterLabels, fmt.Sprintf(T("added_window_chip"), addedWindowLabel(a.addedWindowDays)))
   }
   if len(filterLabels) > 0 && a.filteredHintUnfilteredTotal() > 0 { ... }
   ```
   实际上过滤激活时 `total == 0` 且无搜索词即进入过滤空态：标题
   `T("filtered_empty_title")`，第二行列出当前筛选标签（` · ` 连接），第三行
   `T("search_clear_hint") + " " + a.renderChip(actionClearFilter)`。
   - 仅当不是搜索空态（`searchQuery == ""`）且存在至少一个过滤标签时启用；
     空曲库无过滤仍走原 `EmptyMsg`/`EmptyHints`。
   - 歌单曲目层 `plFavoritesOnly` 由 `a.favoritesFilterActive()` 返回；本地层
     返回 `a.favoritesOnly`。
   - 清除动作键位：本地曲目列表过滤激活时 `Esc` / `library.clear_filter` 已在
     作用域；歌单曲目列表 `plFavoritesOnly` 时 `searchFilterVisible()` 为真，
     `Esc` 清除（`clearPlaylistSearch`）。提示 chip 用 `a.renderChip(actionClearFilter)`
     与既有空态一致。
2. 分组视图（`render_tab_groups.go`）：
   - `len(groups) == 0` 时，若 `a.favoritesOnly || a.addedWindowDays > 0`，
     画 `filtered_empty_title` + 标签行 + `search_clear_hint` chip（`Esc` 已在
     `scopeGroup` 条件绑定 `library.clear_filter`）；否则保持 `no_tracks_hint`。
   - 使用 `centerEmptyLines` 居中多行。
3. i18n：
   - `filtered_empty_title`: "No tracks match the active filters" /
     "当前筛选下没有曲目"
   - 标签复用 `favorites_only_chip`、`added_window_chip`。
4. 测试：构造带/不带过滤的 context 渲染断言包含标题、标签、清除 chip；
   模拟 `Esc` 后恢复正常列表。

## 取舍

- 不在空态里列出所有可用筛选键（会增加噪声）；只列当前生效的筛选标签和
  清除提示，与标题 chip 语义一致。
- 不做「清空所有筛选」新动作，复用既有 `Esc` 级联。

## 文档职责

- `README.md` 功能表补充说明；`CHANGELOG.md` `[Unreleased] ### Added` 追加。
- 规格 delta：`library-browsing` ADDED；`playlist-management` 现有歌单曲目
  空态需求若已要求「显示包含查询词的空态」，只需新增过滤空态 Scenario
  （保持原 Scenario 名称）。
