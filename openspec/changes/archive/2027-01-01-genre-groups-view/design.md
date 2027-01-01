## 决策

- **分组键**：复用 `buildTrackGroups`，新增 `libraryViewGenres` 分支：`key = strings.ToLower(strings.TrimSpace(SanitizeDisplayText(t.Genre)))`，`title = SanitizeDisplayText(t.Genre)`，无副标题。空曲风全部归入空键分组，显示为 `unknown_genre`（英文 `Unknown Genre` / 中文 `未知曲风`）。
- **缓存**：`rebuildGroups` 同时构建 `genreGroups` 与 `genreGroupMaxN`；`activeGroups` 按 `view` 返回对应缓存，其他视图默认 albums，行为不变。
- **下钻与标题**：`groupRef.kind` 记录来源视图；`localTrackListCtx` 的下钻标题按 kind 显示专辑名 / 艺术家名 / 曲风名。
- **导出文件名**：`groupExportName` 对 genres 使用 `groupTitle(g)`（与 artists 一致）。
- **键位**：`0` 绑定 `library.view_genres`，作用于 local track list、分组视图与下钻列表所在 scope；`setLibraryView` 与 `cycleLibraryView` 支持新视图；`o` 循环扩展为 Tracks → Albums → Artists → Genres → Tracks（更新既有单元测试）。
- **共享逻辑**：专辑/艺术家分组已有的渲染、队列、收藏、播放、导出和搜索返回逻辑只判断“是否分组视图”，因此 Genres 自动获得全部能力；`renderGroupList` 仅补充 label/icon 与未知曲风标题。

## 风险

- 键位 `0` 之前无绑定，不与全局键冲突；`keymap.Validate` 会检查 i18n 键完整性。
- 既有测试 `TestCycleLibraryViewAndSearchGuard` 期望三轮循环回到 Tracks，需更新为四轮循环。
