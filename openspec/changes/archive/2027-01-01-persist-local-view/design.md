## 决策

- **设置键**：`store.KeyLocalView = "local_view"`，取值常量 `ValLocalViewTracks/Albums/Artists/Genres`（`library.SortOrderKey` 风格）；解析函数 `parseLocalView` 容忍未知值回退 `libraryViewTracks`。
- **保存时机**：`saveSession` 写入 `KeyLocalView`；`setLibraryView` 与 `cycleLibraryView` 在切换时即时持久化（`a.saveSetting`），避免异常退出丢失。
- **恢复**：`restoredPrefs` 新增 `localView libraryView`；`restorePreferencesMap` 解析；`NewApp` 把 `view` 设到 `LibraryState`，随后 `seedLibraryTracks` 中已有 `rebuildGroups`/`groupsDirty` 流程按需重建缓存。`groupCursor` 恢复为 0。
- **CLI**：`loadSession` 额外读取 `KeyLocalView` 存入 `SessionState.LocalView`（规范化后的字符串，未知/缺失为空串表示默认 tracks）；`--session` 新增 `Local view: <view>`（默认 `tracks`），`--session-json` 新增 `local_view` 字符串字段（默认 `tracks`）。

## 备选方案

- 只保存不即时持久化：异常退出（未走 Cleanup）会丢失，且与 `favorites_only`/`sort_desc` 即时保存不一致；不采纳。

## 风险

- 既有测试断言 `--session` 文本与 JSON 字段集合，需要同步更新；`-update-golden` 无需更新（golden 不涉会话）。
