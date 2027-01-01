# Design: queue-playlist-from-visible

## 决策

- **修饰旗标**：复用现有 `--query`、`--sort-by`、`--limit`、`--sort-desc` 与 `--dry-run`，在 `cli_args.go` 的 `--query` / `--sort-by` / `--limit` 允许列表中加入 `saveQueuePlaylistSet`；`--sort-desc` 已由 `--sort-by` 覆盖，无需额外放行。`--dry-run` 列表已包含 `saveQueuePlaylistSet`。
- **过滤顺序**：读取 `queue_ids` → 映射到曲库曲目（跳过缺失与重复 ID）→ 用共享 `filterTracksByQuery` 过滤 → `sortTracksByField` 排序（`plays` 走缓存计数）→ `applyLimit` 截断 → 用剩余 ID 调 `CreatePlaylistFromTrackIDs`（内部仍按曲库去重）。结果为空时照旧创建空歌单并输出 `Saved 0 tracks to …`，与无修饰旗标行为一致。
- **dry-run**：预览路径走同一过滤 / 排序 / 截断函数，只打印 `Would save N tracks to <unique name>`（既有文案）。
- **函数签名**：`runSaveQueuePlaylist(st, name, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer)`，调用点 `main.go` 传入 `cli.exportQuery` / `cli.sortBy` / `cli.historyLimit`；既有测试调用点改为传入空值。

## 备选方案

- 新增 `--queue-export-playlist` 独立旗标：与 `--save-queue-playlist` 语义重复，放弃。
- 让保存空结果跳过创建：改变既有空队列行为，放弃。

## 文档职责

用户文档 `README.md` 命令行表 `--save-queue-playlist` 行与 `--query` / `--sort-by` / `--limit` 描述；行为契约 `openspec/specs/cli-launcher/spec.md`。
