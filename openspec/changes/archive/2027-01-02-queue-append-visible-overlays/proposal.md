# 浮层显示结果整批入队（`A`）

## Why

本地曲库与歌单曲目层已有 `queue.append_visible`（`A`）把当前显示的全部曲目按显示
顺序整批追加到队列；但最近播放、最常播放、重复曲目与收听统计浮层只能逐条入队
（`e` / `E`）或对单个重复组 / 组行操作，用户想在浮层里「把当前筛选/窗口后的可见
结果整批入队」时缺少入口，与成熟播放器的「把当前列表/筛选结果加入队列」体验不
一致。

## What Changes

- 键位注册表在最近播放、最常播放、重复曲目、收听统计浮层作用域把
  `queue.append_visible` 绑定到 `A`（本地曲库与歌单曲目层的既有 `A` 绑定不变，
  队列浮层不绑定——其可见条目都已在队列中）；帮助浮层与 README 生成键位表同步
  列出。
- 各浮层 `A` 行为：
  - 最近播放：把窗口与过滤后显示的曲目按显示顺序整批追加到队尾；
  - 最常播放：同上（当前排序 / 时间窗口 / 搜索与仅收藏过滤后）；
  - 重复曲目：把每个显示组的最佳成员（与 `w` 导出相同集合）按显示顺序整批追加；
  - 收听统计：把当前窗口与过滤下参与统计的曲目（与 `w` 导出相同集合）整批追加。
- 统一语义：跳过已在队列中的 ID 与可见列表内重复 ID，忽略空 ID 与不在曲库的
  曲目；无新增时队列、既有撤销快照不变并提示 `Already in the queue`（可见列表为空
  时静默 no-op）；有新增时记录一次 5 秒撤销快照并提示 `Queued N tracks`。
- 规格增量：`keybinding-system`（浮层 `A` 键位）、`playback-history`（浮层可见
  曲目整批入队）。

## Capabilities

- `keybinding-system`：浮层作用域 `A` 绑定 `queue.append_visible`。
- `playback-history`：最近播放 / 最常播放 / 重复曲目 / 收听统计浮层整批入队。

## Non-Goals

- 不改变本地曲库与歌单曲目层既有 `A` 行为及其作用域规则。
- 不新增单个 `e` / `E` 语义或快捷键；不修改组行 `Enter` / `e`；队列浮层不新增 `A`。
- 不改动队列持久化格式、跳过标记与撤销窗口时长。

## Impact

- `internal/tui/keymap.go`、`internal/tui/recent.go`、`internal/tui/top_played.go`、
  `internal/tui/duplicates.go`、`internal/tui/listening_stats.go`、
  `internal/tui/queue.go`
- 测试、`README.md`（生成键位表 + 特性行）、`CHANGELOG.md`、`openspec/specs/` 规格增量
