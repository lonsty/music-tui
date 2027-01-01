# Proposal: queue-add-visible-search

## Why

在本地曲库与歌单曲目层，用户可以用搜索（`/`，支持字段前缀、AND 词项、引号短语、`-` 排除）与仅收藏筛选（`F`）把列表缩到想要的子集，但目前只能对光标单首按 `e`/`E` 入队（加入队尾 / 下一首播放）或对整个歌单按 `I`/`H` 入队；成熟播放器（foobar2000、MusicBee）允许把当前过滤 / 搜索结果整批加入播放队列。逐首按 `e` 对长过滤结果不可行。本轮为本地曲库曲目列表（含下钻与仅收藏筛选）与歌单曲目层新增「把当前显示的全部曲目加入队尾」动作，复用既有过滤结果、入队去重与 5 秒撤销机制。

## What Changes

- TUI 本地曲库曲目列表与歌单曲目层新增动作 `queue.append_visible`（绑定 `A`），把当前过滤后可见的全部曲目 ID 按显示顺序追加到队列末尾：跳过已在队列的 ID 与结果内重复 ID，缺失曲目忽略；没有可新增条目时不修改队列且不覆盖既有撤销快照。
- 新增条目时一次性拍撤销快照并提交（`u` 5 秒内恢复入队前队列），状态栏显示新增数量提示（如 `Queued N tracks`）；全部条目都已在队列中时提示 `queue_duplicate`。
- 文档：README 搜索过滤与播放队列说明补充 `A` 整批入队；生成键位块与 golden 更新；CHANGELOG。
- 规格：`library-browsing` 新增批量入队需求；`keybinding-system` 绑定 `queue.append_visible` 到 `A`（本地曲库 / 歌单曲目层作用域）；`playback-queue` 说明批量入队去重与撤销语义。

## Capabilities

- `library-browsing`：曲库与歌单可见结果整批入队。
- `keybinding-system`：`queue.append_visible` 绑定 `A`。
- `playback-queue`：批量入队去重与撤销语义。

## Non-Goals

- 不新增队列浮层键位；不改变单曲 `e`/`E`、歌单列表 `I`/`H` 与分组 `I`/`H` 语义。
- 不支持整批插入队首（下一首播放仍是单曲 / 整单场景）。
- CLI 不新增旗标（`--search-queue`、`--queue-playlist` 已覆盖）。

## Impact

- `internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/keys_tracklist_shared.go`、`internal/tui/queue.go`、`README.md`、测试与规格。
