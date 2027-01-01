# Design: playlist-list-sort-desc

## 决策

- **方向状态**：`App` 新增 `plListSortDesc bool`；`o` 循环切换字段时重置为 `false`（正序），`O` 切换方向并保持当前字段（若当前为默认字段 `playlistListSortDefault`，按名称字段排序并置 `desc=true`）。两者都重建列表、保持选中歌单、写 5 秒撤销快照并持久化新顺序。
- **共享比较器**：把 `sortPlaylistList`（CLI）里的字段比较逻辑抽到 `sortPlaylistSlice(pls []store.Playlist, field string)`，TUI `sortPlaylistList` 直接调用（字段名映射：default→name、tracks、duration、added），倒序时由调用方 `slices.Reverse` 或比较器取反。Favorites 始终由调用方固定在首位。
- **持久化**：与既有 `o` 排序一致，调用 `cmdReorderPlaylistsWithStatus` 写回 `playlists.position`；不新增 settings 键，重启后保持排序后的实际顺序（现有行为）。
- **状态提示**：复用 `T("sort_status")` + `" " + T("sort_desc_suffix")`（与曲库 `O` 的提示一致），英文 `Sort: Name ↓` / 中文 `排序：名称 ↓`。

## 备选方案

- 让 `o` 循环包含「字段 × 方向」两倍项：需要把 4 字段循环扩成 8 步，用户按 `o` 找字段变慢；改用独立 `O` 与曲库/队列/歌单曲目层保持一致。
- 持久化 `plListSortDesc` 到 settings：与 `plListSort` 本身不持久化不一致，放弃。

## 文档职责

用户文档 `README.md` 功能表与生成键位块；行为契约 `openspec/specs/playlist-management/spec.md` 与 `keybinding-system/spec.md`。
