# 搜索无结果空态的清除芯片文案一致化（易用性收尾）

## Why

各列表/浮层在「搜索无结果」空态都显示「无匹配 “查询词” + 清除筛选 + 芯片」，但
帮助浮层与设置浮层的芯片用的是打开搜索的 `/ Search help`、`/ Search settings`
（动作是重新进入搜索编辑态），而其他视图用 `Esc` 清除筛选芯片。用户在无结果
空态看到 `/` 芯片会以为要再搜一次，清除路径不清楚；且帮助浮层无结果空态只有
标题行搜索输入，输入框关闭后（Enter 保留查询）只能看到芯片却不知按什么键清掉。

## What Changes

- 共享搜索无结果空态统一使用「清除筛选 `Esc`」芯片语义：
  - 帮助浮层 `renderHelpOverlay` 无匹配空态：`search_clear_hint` 后芯片从
    `actionHelpSearch`（`/`）改为 `actionClearFilter`（`Esc`）？——注意：帮助浮层
    当前作用域 Esc 是关闭整个帮助浮层，不是清除过滤；规格要求「再次按 `/` 以当前
    查询词重新编辑，`Esc` 取消并清除过滤」仅在搜索输入态成立。为不改变键位语义，
    本变更改为：帮助/设置无匹配空态文案中的芯片改用共享 `search_clear_hint` 语义
    并追加注册表芯片 `actionHelpSearch` / `actionSettingsSearch` 的显式标签
    「Search help / Search settings」——即保留 `/` 重新编辑路径，同时文案从
    「清除筛选」改为更准确的「编辑搜索词」。
- 具体实现：
  - i18n 新增 `search_edit_hint`: EN "Edit search" / ZH "编辑搜索词"。
  - `renderHelpOverlay`（`overlays.go:366`）与 `renderSettingsOverlay`
    （`overlays.go:1060`）无匹配空态第二行改为 `T("search_edit_hint") + " " +
    a.renderChip(actionHelpSearch / actionSettingsSearch)`。
  - 其余无结果空态（队列/最近/最常/重复/收听统计/添加歌单/歌单列表/本地/
    歌单曲目/分组）保持 `search_clear_hint` + `Esc` 芯片不变。
- 规格 delta：
  - `keybinding-system` MODIFIED 「帮助浮层内搜索」: 补充无匹配空态的行文案与
    `/` 编辑芯片说明（保留既有 Scenario 名称，新增 Scenario）。
  - `settings-session` MODIFIED 「设置搜索」: 同样补充。
- 测试：`internal/tui/search_edit_hint_test.go` 断言帮助与设置无匹配空态显示
  `Edit search` + `/` 芯片、不显示 `Clear the filter`；其他无结果空态仍显示
  `Clear the filter` + `Esc`。
- 文档：README 帮助搜索 / 设置搜索功能行补充无结果空态说明；CHANGELOG
  `[Unreleased] ### Changed` 一条。

### Non-Goals

- 不改变键位绑定、作用域或搜索语义。
- 不改变任何浮层的清除行为。
- 不修改版本号。

## Capabilities

`keybinding-system`、`settings-session`。

## Impact

- `internal/tui/i18n.go`、`internal/tui/render_overlays.go`
- 测试：`internal/tui/search_edit_hint_test.go`
- `README.md`、`CHANGELOG.md`
