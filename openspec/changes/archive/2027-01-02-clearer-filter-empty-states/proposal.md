# 过滤后空态的说明与一键清除（易用性收尾）

## Why

当前多个列表在「过滤生效导致 0 条结果」时只显示空列表文案或通用空态，没有告诉
用户是哪个筛选造成的，也无法用提示的按键直接清除：

1. 本地曲库曲目列表与下钻列表：开启「仅收藏」或「最近添加」窗口后若 0 条结果，
   面板只显示 `no_tracks_hint`（「没有曲目 — 打开设置并重新加载音乐库」），
   与真正空库完全相同，误导用户去设置重载，且未提示 `Esc`/清除筛选键。
2. 歌单曲目列表：开启「仅收藏」或名称过滤后 0 条结果，显示「暂无曲目」+ 添加曲目
   提示，同样与真空歌单混淆。
3. 专辑/艺术家/曲风分组视图：仅收藏或最近添加过滤后 0 个分组时同样只显示
   `no_tracks_hint`，不区分过滤空态。
4. 添加歌单曲目：以上列表的空态没有任何清除入口（`x` 清除筛选在曲目列表底层
   被其它动作占用，用户只能猜 `Esc`/`F`）。

## What Changes

- 共享曲目列表渲染（`internal/tui/render_tracklist_shared.go`）：当列表为空、
  没有搜索词且存在过滤条件（本地：仅收藏 / 最近添加；歌单：仅收藏）时，
  不再显示通用空态或「暂无曲目」，而是显示本地化的「筛选后没有曲目」说明
  （按当前生效的筛选拼接标签，如 `Favorites only`、`Added: last 7 days`）
  以及注册表生成的清除筛选提示 chip（`Esc` / `library.clear_filter`）。
- 歌单曲目列表存在名称查询且无匹配时，沿用现有的「无匹配 + 清除筛选」空态。
- 分组视图渲染（`internal/tui/render_tab_groups.go`）：分组为空且存在过滤条件
  （仅收藏 / 最近添加）时显示同样的筛选空态说明与 `Esc` 清除提示 chip；
  无过滤且曲库为空时保持原 `no_tracks_hint`。
- 新增 i18n 字符串 `filtered_empty_title`（中英文）及筛选标签复用现有
  `favorites_only_chip` / `added_window_chip` 的文案键。
- `internal/tui/filter_empty_state_test.go`：覆盖本地曲目列表、下钻列表、
  歌单曲目列表、分组视图在仅收藏 / 最近添加 / 名称过滤下无结果时的空态文案与
  清除提示，并验证空库无过滤时原空态不变。
- 文档：README 功能表相应行补充过滤空态说明；CHANGELOG `[Unreleased] ### Changed`
  或 `### Added` 追加一条。

### Non-Goals

- 不改变任何过滤规则、光标、排序或持久化键。
- 不新增键位、不修改键位作用域或 README 生成键表。
- 不修改浮层（队列/历史/统计/重复曲目/添加歌单）的空态——它们已分别有
  `overlay_favorites_empty` 与无匹配空态。
- 不修改版本号。

## Capabilities

- `library-browsing`：新增「过滤空态说明与清除提示」需求；`playlist-management`
  的歌单曲目层级空态跟随共享曲目列表行为。

## Impact

- `internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_groups.go`、
  `internal/tui/i18n.go`
- 测试：`internal/tui/filter_empty_state_test.go`
- `README.md`、`CHANGELOG.md`
- 规格：`openspec/specs/library-browsing`、`openspec/specs/playlist-management`
