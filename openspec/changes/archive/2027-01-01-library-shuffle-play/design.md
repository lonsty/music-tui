# Design: library-shuffle-play

## 决策

- **动作入口**：在共享 track-list 引擎 `handleSharedTrackListAction` 处理 `actionShufflePlay`（`library.shuffle_play`）：用 `ctx.Count()` / `ctx.TrackAt(pos)` 收集可见曲目，逆序 Fisher-Yates 使用已有的 `playlistShuffleRand`，重写 `a.filteredIdxs` 为打乱后的索引（通过 ID→位置映射）、`rebuildFilteredPos`、`recalcLocalTotalDur`、`shuffleIDs = nil`、`cursorPos = 0`、`syncRowMarquee`，然后返回 `a.cmdPlayTrack(0)`（与 `shufflePlayGroup` 同一路径）。
- **作用域**：只在 `scopeLocalTracks` 生效。`S` 已被 `scopePlaylistList`（`playlist.shuffle_play`）、`scopeGroup`（`library.shuffle_play_group`）、`scopePlaylistTracks`（`playlist.shuffle`）与队列浮层（`queue.shuffle`）使用，注册表允许同一物理键绑定到不同作用域的不同动作；`Validate` 按作用域查重，因此无冲突。
- **空列表**：可见曲目为 0 时直接返回 nil，不改变当前播放与状态消息。

## 备选方案

- 复用 `playlistPlayMsg`：该消息会重建 filteredIdxs 并依赖 store 读歌单，本地曲库无歌单；直接改写 `filteredIdxs` 并 `cmdPlayTrack(0)` 更直接。
- 复用 `m` 切随机模式：会改持久化播放模式，与「一次性随机播放」直觉不符。

## 文档职责

用户文档 `README.md` 功能表与生成键位块；行为契约 `openspec/specs/library-browsing/spec.md` 与 `keybinding-system/spec.md`。
