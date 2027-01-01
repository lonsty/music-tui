# Design: queue-add-visible-search

## 决策

- **键位**：本地曲库与歌单曲目层已占用的键中 `A` 未被使用（`a` 为添加到歌单、`E` 为单曲下一首播放、`I`/`H` 在歌单列表与分组作用域为整单/整组入队），选 `A` 作为「Append visible」的 mnemonic 与 `e`/`E` 相邻且不与大写 `O`/`F`/`X`/`L` 冲突。
- **动作入口**：在共享 track-list 引擎 `handleSharedTrackListAction` 的 `actionQueueAppendVisible` 分支里处理：用 `ctx.Count()`/`ctx.TrackAt(pos)` 取得当前过滤 / 排序 / 下钻 / 仅收藏视图的可见列表，因此本地库（含下钻、仅收藏、搜索、排序）与歌单曲目层自动行为一致，无需改 context 定义。
- **去重与计数**：遍历可见条目，先跳过空 ID，再用 `enqueue(id, false)` 追加；`enqueue` 已对已在队列的 ID 返回 false，另用本地 `seen` 跳过可见列表内部重复。实际追加 >0 时 `commitQueueUndo` 并提示 `Queued N tracks`；为 0 时丢弃快照并提示 `queue_duplicate`（列表为空时静默 no-op）。
- **撤销**：只拍一次快照，`u` 在队列浮层按既有 `undoClear` 路径一次恢复整批。

## 备选方案

- 整批插入队首：会反转显示顺序或需要构造逆序，语义模糊，放弃。
- 在 context 上新增 `VisibleIDs` 回调：共享引擎已有 `Count`/`TrackAt`，无需新增接口。

## 文档职责

用户文档 `README.md` 搜索过滤行与自动生成键位块；行为契约 `openspec/specs/library-browsing/spec.md`、`keybinding-system/spec.md`、`playback-queue/spec.md`。
