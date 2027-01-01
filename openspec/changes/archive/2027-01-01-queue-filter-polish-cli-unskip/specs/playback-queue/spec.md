## ADDED Requirements

### Requirement: 队列隐藏跳过视图头部芯片与空态

队列浮层的隐藏跳过视图（`queue_hide_skipped` / `qHideSkipped`）生效时，非搜索态标题行 SHALL 在宽度允许时追加本地化隐藏计数芯片（英文 `⊘ N hidden`、中文 `⊘ 已隐藏 N`，N 为仍在队列中的跳过条目数）并附带 `queue.toggle_hide_skipped` 键位提示；宽度不足时 SHALL 省略该芯片而不换行或截断标题；无色终端（Ascii）SHALL 输出纯文本。隐藏跳过生效且搜索查询为空、可见条目为 0 时 SHALL 显示本地化全隐藏空态 `queue_hide_skipped_empty` 与清除筛选提示及清除芯片，而不是带空查询词的无结果文案；搜索查询同时生效且无匹配时 SHALL 保持原无结果空态；队列本身为空时 SHALL 仍显示 `queue_empty`。

#### Scenario: 隐藏视图显示计数芯片

- **WHEN** 队列 3 条中 1 条标记跳过，用户在队列浮层按 `M` 开启隐藏跳过
- **THEN** 标题行显示 `⊘ 1 hidden` 芯片与 `M` 键位提示，不显示可见跳过数徽章

#### Scenario: 全部隐藏时显示专用空态

- **WHEN** 队列所有条目均被标记跳过且用户开启隐藏跳过（无搜索查询）
- **THEN** 浮层显示 `queue_hide_skipped_empty` 文案与清除提示及清除芯片，不显示 `No results for ""`

#### Scenario: 搜索无匹配保持搜索空态

- **WHEN** 隐藏跳过生效时用户输入不匹配任何未跳过条目的查询
- **THEN** 浮层显示包含查询词的无结果空态与清除提示

#### Scenario: Ascii 终端纯文本

- **WHEN** 在 Ascii 颜色配置下渲染隐藏跳过视图标题与全隐藏空态
- **THEN** 输出不包含任何 SGR 转义序列
