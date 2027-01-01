# Proposal: queue-playlist-from-visible

## Why

`--queue-playlist <name>` 把整个歌单的曲目追加到持久化队列，`--queue-playlist-next` 插到队首；两者都支持 `--query / --sort-by / --limit`。但用户若在命令行里想「把队列里当前可见（过滤 / 排序后）的曲目另存为一个新歌单」，只能用 `--save-queue-playlist <name>` 保存全部队列（含缺失条目跳过），无法按查询（共享搜索语义）或按 `--sort-by` 过滤后保存，也不能在 `--dry-run` 时预览会保存多少曲目。成熟播放器（foobar2000 的「Save queue as playlist」、MusicBee 的「Send to > Playlist」）允许对当前队列做筛选后另存。本轮扩展 `--save-queue-playlist`：接受 `--query`、`--sort-by`、`--limit`、`--sort-desc` 并在写入前按同一套共享语义处理队列曲目，同时补齐 `--dry-run` 预览与测试。

## What Changes

- `--save-queue-playlist <name>` 支持 `--query <查询>`（共享搜索语义过滤队列中仍在曲库的曲目）、`--sort-by <字段>`（共享排序字段，按排好序的结果写入新歌单）、`--sort-desc` 反转与 `--limit <N>` 截断；结果为空时不创建歌单并打印 `Saved 0 tracks to <name>`? 与既有行为对齐：仍创建空歌单（与无过滤时一致）或跳过创建？保持既有「总是创建新歌单」—空结果创建空歌单并打印 `Saved 0 tracks to <name>`。
- `--save-queue-playlist` 支持 `--dry-run`：只打印 `Would save N tracks to <name>` 不做任何写入。
- 新歌单名仍走去重/`UniqueCopyName` 规则（已在 CLI 中处理）；帮助文本与 README 说明新增修饰旗标组合。
- 规格：`cli-launcher` 新增/修改「队列保存为歌单命令行」需求，补充过滤排序截断与 dry-run 摘要及错误退出码。

## Capabilities

- `cli-launcher`：队列另存为歌单支持查询过滤、排序、截断与 `--dry-run`。

## Non-Goals

- 不新增独立旗标；仅扩展既有 `--save-queue-playlist` 的修饰旗标组合。
- 不改变 `--queue-playlist` / `--queue-playlist-next` / `--queue-playlist-insert` 语义。
- 不改动 TUI 队列浮层 `s` 另存为歌单（已支持过滤后可见条目——如未支持则同时让 TUI `s` 保存当前过滤后的可见队列条目？本轮聚焦 CLI）。

## Impact

- `cmd/music-tui/cli_queue.go`、`cmd/music-tui/cli_args.go`（`--save-queue-playlist` 的修饰旗标允许列表 / 冲突检查）、`main.go` 调用点、`README.md`、测试与 `openspec/specs/cli-launcher/spec.md`。
