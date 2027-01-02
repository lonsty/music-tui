# 数据存储文档补充与空库提示文案统一（收尾：文档 + 体验）

## Why

1. `--export-backup` / `--import-backup` / `--check-db` / `--db-orphans` /
   `--prune-orphans` / `--vacuum-db` 这一组数据安全与维护命令只在命令行表出现，
   README「数据存储」章节未说明数据库位置、备份恢复与完整性检查流程，普通用户
   不会翻到 950 行找备份方式。
2. 空库空态文案 `no_tracks_hint` 写「没有曲目 — 打开设置并重新加载音乐库」
   （英文 "open Settings and reload the library"），而上一轮已经把空态的 chip
   改成直接的 `Ctrl+R Reload library` 与 `, Settings`；文案仍暗示必须进设置
   才能重载，与新 chip 自相矛盾。

## What Changes

- `README.md`「数据存储 / Data Storage」小节：
  - 说明 `music-tui.db` 含曲库、设置、播放日志/统计与会话，属于本地唯一状态；
  - 增加「备份与恢复」子段：`--export-backup <路径>`（一致性快照，支持
    `--dry-run`）、`--import-backup <路径>`（校验后整体恢复）、`--check-db`
    完整性检查、`--db-orphans` / `--prune-orphans` 孤儿记录清理、
    `--vacuum-db` 压缩，并说明这些命令在 TUI 之外运行更安全。
  - 指向命令行表详细参数。
- `internal/tui/i18n.go`：`no_tracks_hint` 改为
  EN `"No tracks yet — reload the library, or open Settings to change the music directory"`
  / ZH `"没有曲目 — 按 Ctrl+R 重新加载曲库，或打开设置修改音乐目录"`
  （保留原键名 `no_tracks_hint`，仅改文案）。
- 规格 delta：
  - `library-browsing` MODIFIED 「过滤空态说明与清除提示」：把空库文案表述与
    「不再只提示去设置重载」对齐（保留原 Scenario 名称，只更新描述）。
- 测试：`internal/tui/empty_state_reload_hint_test.go` 增加对空库文案不再要求
  “open Settings and reload” 的断言（新文案含 reload 与 Settings 语义），并
  确认英文/中文空库文案均非空且包含 `Reload`/`重新加载曲库`。
- `CHANGELOG.md` `[Unreleased] ### Changed` 一条。

### Non-Goals

- 不新增任何 CLI 选项或键位。
- 不修改空态 chip 的生成逻辑。
- 不修改版本号。

## Capabilities

`library-browsing`（空库提示文案）。

## Impact

- `README.md`、`CHANGELOG.md`、`internal/tui/i18n.go`
- 测试：`internal/tui/empty_state_reload_hint_test.go`
