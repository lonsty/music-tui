# 空曲库空态给出直接的 `Ctrl+R` 重载提示（易用性收尾）

## Why

真正空曲库时，本地曲目列表与分组视图显示 `no_tracks_hint`（「没有曲目 — 打开设置
并重新加载音乐库」），只在下方附一个 `, Settings` chip；但重新加载曲库实际是
全局 `Ctrl+R`（`global.reload`）动作，不必先打开设置。空态引导让用户绕路，且
歌单空列表（无任何歌单）与空歌单只提示新建 / 添加曲目，没有提示从空曲库状态
如何先导入音乐。

## What Changes

- 本地曲目列表空态（无过滤、空曲库）：`no_tracks_hint` 文案保持不变，动作提示
  改为注册表生成的 `Ctrl+R Reload library` 与 `, Settings` 两个 chip（先重载、
  后设置），均取自键位注册表。
- 分组视图空态（无过滤、空曲库）：与本地曲目列表空态一致，显示
  `no_tracks_hint` + `Ctrl+R` / `, Settings` 两个 chip（多行逐行居中）。
- 歌单曲目列表空歌单（无过滤）：保留 `playlist_tracks_empty` 与 `a` 添加曲目
  chip，并追加 `Ctrl+R` 重载 chip，便于空歌单用户直接重扫曲库。
- `internal/tui/i18n.go` 不变（`no_tracks_hint` 文案不动，避免破坏既有断言与
  golden）；新增/调整渲染辅助以复用注册表 chip 拼接。
- 测试：`internal/tui/empty_state_reload_hint_test.go`：本地空库显示 Ctrl+R 与
  Settings chip、分组空库显示同样 chip、歌单空曲目显示 Ctrl+R 与添加 chip、
  过滤空态不显示 reload chip（仍走筛选空态）。
- 文档：README「快速上手」补充空库时可 `Ctrl+R` 直接重扫；CHANGELOG
  `[Unreleased] ### Changed` 追加一条。

### Non-Goals

- 不改变任何键位绑定、作用域、过滤行为或空态文案的本地化键。
- 不改变浮层空态（队列/历史/统计/重复/添加歌单）的逻辑。
- 不修改版本号。

## Capabilities

- `library-browsing`：修改「过滤空态说明与清除提示」的空库分支，新增 Scenario
  覆盖空库重载 chip。
- `playlist-management`：歌单曲目空态 Scenario 补充重载 chip。

## Impact

- `internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_groups.go`、
  `internal/tui/context_local.go`、`internal/tui/context_playlist.go`
- 测试：`internal/tui/empty_state_reload_hint_test.go`
- `README.md`、`CHANGELOG.md`
- 规格：`openspec/specs/library-browsing`、`openspec/specs/playlist-management`
