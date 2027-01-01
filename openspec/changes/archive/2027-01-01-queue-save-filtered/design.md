# Design: queue-save-filtered

## 决策

- **可见条目来源**：`queueViewLen()` 返回 `qFiltered` 长度（过滤生效时）或完整队列长度；`queueIDAt(pos)` 返回显示位置对应的 ID。`cmdSaveQueuePlaylist` 改为遍历 `0..queueViewLen()-1` 收集 ID，既保持未过滤时完整队列顺序，又在过滤时只取过滤结果。
- **空判定**：`actionQueueSavePlaylist` 以 `queueViewLen() == 0` 判定为空（过滤后 0 条同样提示 `queue_empty`，不创建歌单）。
- **重名**：沿用 `CreatePlaylistFromTrackIDs` 的自动后缀，不新增逻辑。

## 备选方案

- 新增独立键 `S` 保存过滤结果：与 `s` 语义重叠且 `S` 已被队列随机重排占用，放弃。

## 文档职责

用户文档 `README.md` 播放队列行；行为契约 `openspec/specs/playback-queue/spec.md`。
