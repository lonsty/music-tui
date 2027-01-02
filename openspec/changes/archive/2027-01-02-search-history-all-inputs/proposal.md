# 所有搜索输入共享查询历史导航

## Why

共享搜索输入框由本地曲库、歌单曲目、歌单列表、队列、最近播放、最常播放、重复
曲目、收听统计、添加到歌单、帮助与设置浮层共用，但 `Ctrl+P` / `Ctrl+N` /
`Ctrl+X` 查询历史只在主搜索处理器（`handleSearchAction`）里被处理；各浮层的
搜索输入处理器直接把 `scopeInputSearch` 的导航动作交给文本输入或自行分派，导致
在浮层搜索里按 `Ctrl+P`/`Ctrl+N` 无法回填历史查询（按键被当成未绑定文本键或
被忽略），与主搜索行为不一致。

## What Changes

- 把查询历史动作（`library.search_history_prev` / `library.search_history_next` /
  `library.search_history_delete`）接入所有浮层搜索输入处理器：队列、最近播放、
  最常播放、重复曲目、收听统计、添加到歌单、歌单列表与歌单曲目的搜索状态；
  `Ctrl+P` 回填更早查询、`Ctrl+N` 前进并在越过最新后恢复草稿、`Ctrl+X` 删除当前
  回填条目，回填后同步重算当前浮层的过滤结果。
- 保持既有「已提交查询去重入历史」语义不变：仅在主搜索提交（Enter / Ctrl+J）
  记录查询；浮层搜索历史浏览只读取同一持久化历史，不改变其内容（除非 Ctrl+X
  删除）。
- 帮助与设置浮层的搜索处理器同样支持这三个历史动作（共享输入框行为一致）。
- 规格增量：`library-browsing`（查询历史在全部搜索输入可用）；
  `keybinding-system` 既有作用域契约不变，无需修改键位表。

## Capabilities

- `library-browsing`：查询历史导航与删除在全部搜索输入作用域的可用性。

## Non-Goals

- 不改变查询历史的持久化格式、去重规则与上限。
- 不改变浮层搜索过滤语义、Enter/Esc 行为或键位绑定。
- 不记录浮层内输入为新的历史提交（保持既有契约）。

## Impact

- `internal/tui/keys_search.go`、`internal/tui/duplicates.go`、
  `internal/tui/listening_stats.go`、`internal/tui/keys_overlays.go`、
  `internal/tui/keys_playlist.go` 等搜索处理器；`README.md`、`CHANGELOG.md`、
  规格与测试。
