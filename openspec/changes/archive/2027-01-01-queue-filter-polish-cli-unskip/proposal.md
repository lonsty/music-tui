# 队列隐藏跳过视图提示与 CLI 批量取消跳过

## Why

队列浮层开启「隐藏跳过」后，被隐藏条目不可见、标题栏仅显示可见跳过数（恒为 0），
用户无法从头部判断当前处于隐藏视图、也无法得知隐藏了多少条；当队列全部条目都被
跳过时，空态复用了带空查询词的无结果文案 `No results for ""`，语义混乱。

CLI 已有 `--queue-skip-playlist` / `--queue-skip-search` 批量标记跳过，但缺少对称的
按歌单 / 按搜索批量**取消**跳过能力，脚本只能逐路径 `--queue-unskip <路径>`。

## What Changes

- 队列浮层标题在隐藏跳过视图生效且宽度允许时追加本地化隐藏计数芯片（`⊘ N hidden`
  / `⊘ 已隐藏 N`）并附 `queue.toggle_hide_skipped` 键位提示；Ascii 终端输出纯文本。
- 队列全部条目都被隐藏（无搜索查询）时显示专用空态 `queue_hide_skipped_empty` 与
  清除提示 / 清除芯片；搜索查询同时存在且无匹配时保持原无结果空态。
- CLI 新增可重复旗标 `--queue-unskip-playlist <歌单名>` 与
  `--queue-unskip-search <查询>`，把目标歌单曲目或按共享搜索语义命中的已入队条目
  清除跳过标记；未知歌单退出 1，空值退出 2；可与 `--queue-skip` /
  `--queue-skip-playlist` / `--queue-skip-search` / `--queue-unskip` 组合为同一次
  操作（先跳过再取消跳过，取消优先）；输出 `Unskipped N queued tracks`，
  `--dry-run` 只打印预览且不写库。
- 规格增量：`playback-queue`（隐藏跳过视图芯片与空态）、`cli-launcher`（CLI 批量
  取消跳过）；README 特性行与 CLI 表、CHANGELOG、测试同步更新。

## Capabilities

- `playback-queue`：队列隐藏跳过视图的头部芯片与全隐藏空态。
- `cli-launcher`：`--queue-unskip-playlist` / `--queue-unskip-search` 旗标。

## Non-Goals

- 不改变 `queue_hide_skipped` 的持久化语义与 `M` 键切换行为。
- 不改变队列可见条目的搜索语义、队列顺序或跳过标记存储格式。
- 不新增 TUI 键位，不修改 README 自动生成的快捷键表。

## Impact

- `internal/tui/render_overlays.go`、`internal/tui/i18n.go`、`internal/tui/queue_skip.go`
- `cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_queue.go`、`cmd/music-tui/main.go`
- `README.md`、`CHANGELOG.md`、规格文件与测试。
