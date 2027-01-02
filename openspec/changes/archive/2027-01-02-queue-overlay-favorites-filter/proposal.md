# 队列浮层仅收藏筛选（`F`）

## Why

队列浮层支持 `/` 搜索与 `M` 隐藏跳过，但无法只看收藏曲目；其他浮层（最近播放、
最常播放、重复曲目、收听统计）在上一轮已支持 `F` 仅收藏筛选，队列浮层缺失同样
能力。用户希望在大队列中只保留喜欢的曲目再播放、导出或另存为歌单，因此本轮把
仅收藏筛选补齐到队列浮层，行为与其他浮层保持一致（会话级、不持久化、可组合）。

## What Changes

- 键位注册表在 `overlay.queue` 作用域把 `library.only_favorites` 绑定到 `F`；
  队列浮层按 `F` 切换仅收藏筛选：只显示收藏集合中的队列条目（缺失条目与未加载
  收藏集合不命中），可与 `/` 搜索与 `M` 隐藏跳过叠加。
- 标题显示本地化仅收藏芯片（`Favorites only` / `仅收藏` + `F` 键位提示），状态栏
  显示 `Favorites only: on/off`；宽度不足时沿用现有芯片裁剪逻辑。
- 筛选只影响显示，不修改队列内容与顺序；导航、播放、移除、移动、导出（`w`）与
  另存为歌单（`s`）继续作用于过滤后的可见条目；队列变化、清空、排序/反转/去重/
  洗牌及级联清除过滤时同步清除仅收藏标记。
- 无命中空态：无搜索查询且仅收藏筛选中显示 `overlay_favorites_empty` 与清除提示；
  与搜索叠加且无匹配时保持搜索无结果空态；队列本身为空仍显示 `queue_empty`。
- 关闭浮层与 `Esc` 清除过滤时重置仅收藏标记（不持久化到设置）。
- 规格增量：`playback-queue`（队列浮层仅收藏筛选）与 `keybinding-system`（队列
  浮层 `F` 键位）；README 生成快捷键表与播放队列特性行、CHANGELOG、测试同步。

## Capabilities

- `playback-queue`：队列浮层仅收藏筛选的组合、标题芯片、空态与清除语义。
- `keybinding-system`：队列浮层 `F` 键位注册与帮助/README 生成表。

## Non-Goals

- 不持久化队列浮层的仅收藏状态（与其他浮层一致，关闭即清除）。
- 不修改 `favorites_only` / `playlist_favorites_only` 设置及其他作用域的 `F`。
- 不改变队列隐藏跳过持久化与搜索语义。

## Impact

- `internal/tui/keymap.go`、`internal/tui/state.go`、`internal/tui/queue.go`、
  `internal/tui/render_overlays.go`
- `README.md`、`CHANGELOG.md`、规格与测试、golden 帮助快照。
