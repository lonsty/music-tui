# Design

## 状态与过滤

- `QueueState` 新增 `qFavoritesOnly bool`（会话级，任何路径都不写设置）。
- `queueFilterVisible()` 改为 `qQuery != "" || qHideSkipped || qFavoritesOnly`。
- `queueEntryVisible(id)` 追加：`qFavoritesOnly && !a.favoriteID(id)` 不命中（缺失
  曲目 ID 不在曲集中自然不命中）。
- `rebuildQueueVisibleFilter` 与 `applyQueueFilter` 的「无过滤」快路径都加入
  `!a.qFavoritesOnly` 判断；`refreshQueueFilter` 同。
- `toggleQueueFavoritesOnly()` 翻转标志、调用 `rebuildQueueVisibleFilter()`、
  `keepQueueCursorVisible()`，设置 `favorites_only_on` / `favorites_only_off`
  状态提示（2 秒）；关闭时保持原游标对应条目（rebuild 已按先前 real index 恢复）。
- `clearQueueFilter()` 重置 `qFavoritesOnly=false`；洗牌 / 去重 / 反转 / 移除缺失 /
  排序 / 清空的级联过滤清除块同样把 `qFavoritesOnly=false` 清掉；`closeOverlay`
  在队列分支重置 `qFavoritesOnly`（并保留既有 qQuery/qHideSkipped 行为）。

## 渲染

- 标题：在隐藏芯片与排序芯片之外，`overlayFavoritesOnlyChip(a.qFavoritesOnly)`
  追加到标题（与其他浮层同一芯片样式与 `F` 键位提示）。
- 空态顺序：队列空 → `queue_empty`；`viewLen==0` 且 `qQuery==""` 且 `qHideSkipped`
  → 全隐藏空态；`viewLen==0` 且 `qQuery==""` 且 `qFavoritesOnly` →
  `overlay_favorites_empty`；否则原搜索无结果空态。

## 键位与文档

- `keymap.go` 中 `actionFavoritesOnly` 的 scopes 追加 `scopeOverlayQueue`；
  `handleQueueAction` 增加 `case actionFavoritesOnly: a.toggleQueueFavoritesOnly()`。
- `go generate ./...` 更新 README 生成键位表；golden 帮助快照随注册表刷新。

## 文档职责

行为契约 `openspec/specs/playback-queue/spec.md` 与
`openspec/specs/keybinding-system/spec.md`；用户文档 README；变更记录 CHANGELOG。
