# 歌单列表整批入队（`A`）

## Why

歌单列表层级已有 `I` / `H` 把当前选中的单个歌单整单追加或下一首播放，也有
`W` 把当前过滤后的可见歌单批量导出；但没有一次把当前显示的全部歌单（名称查询
与仅缺失过滤后的可见歌单）的曲目整批加入队列的入口。专辑 / 艺术家 / 曲风分组视图
与浮层在上两轮已经提供 `A`（`queue.append_visible`）整批入队，歌单列表仍缺失同等
能力：用户想「把筛选出的全部歌单按显示顺序排队播放」只能逐个歌单按 `I`。

## What Changes

- 键位注册表在歌单列表作用域（`scopePlaylistList`）把 `queue.append_visible`
  绑定到 `A`；帮助浮层与 README 生成键位表同步列出。
- 歌单列表按 `A`：按当前显示顺序（已应用名称查询与仅缺失过滤）遍历可见歌单，
  逐个从存储加载其有效曲目（`GetPlaylistTracks`，跳过已不在曲库的孤立引用），
  按歌单顺序与曲目顺序展开为单一列表后整批追加到队尾。
- 语义复用 `appendVisibleIDsToQueue`：跳过空 ID、列表内重复 ID 与已在队列中的
  ID；无新增时队列与既有撤销快照不变并提示 `Already in the queue`（无可见歌单
  或歌单无有效曲目时静默 no-op）；有新增时记录一次 5 秒撤销快照并提示
  `Queued N tracks`。加载在异步命令中完成（同 `I` / `H` 的 `cmdQueuePlaylist`
  模式），结果经新的消息类型回到 `Update` 后再调用共享助手。
- 规格增量：`keybinding-system`（MODIFIED 可见曲目整批入队键位）、
  `playlist-management`（ADDED 歌单列表整批入队）。

## Capabilities

- `keybinding-system`：歌单列表作用域 `A` 绑定 `queue.append_visible`。
- `playlist-management`：歌单列表整批入队。

## Non-Goals

- 不改变单歌单 `I` / `H`、`P` 播放、`W` 批量导出与 `o` / `O` 排序的既有语义。
- 不改变歌单过滤、缺失过滤或持久化格式。
- 不新增队列操作或撤销窗口时长。

## Impact

- `internal/tui/keymap.go`、`internal/tui/keys_playlist.go`、
  `internal/tui/actions_playlist.go`、`internal/tui/update.go`、
  `internal/tui/queue.go`（如需要）
- 测试、`README.md`（生成键位表 + 特性行）、`CHANGELOG.md`、`openspec/specs/` 规格增量
