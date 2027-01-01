## ADDED Requirements

### Requirement: 界面主题设置

设置面板 SHALL 在图标集字段之后新增「主题」字段，确认动作按 Mocha、Macchiato、Frappé、Latte 的顺序循环切换并立即持久化设置键 `theme`（值 `mocha`、`macchiato`、`frappe`、`latte`）；浏览态显示当前主题名称，切换后状态栏显示本地化瞬态提示，界面全部颜色（面板与浮层边框、选中行背景、文字、状态栏、标题渐变、歌词装饰线、进度条、封面占位框）SHALL 立即按新主题调色板渲染且不复用旧主题缓存；应用启动 SHALL 恢复已保存主题，缺失或未知值 SHALL 回退到 Mocha；退出会话 SHALL 保存当前主题；无色终端 SHALL 保持纯文本输出。

#### Scenario: 循环切换主题

- **WHEN** 用户在主题字段连续触发确认动作四次
- **THEN** 主题依次变为 Macchiato、Frappé、Latte 与 Mocha 并持久化到设置键 `theme`
- **AND** 状态栏显示新主题名称的本地化瞬态提示

#### Scenario: 切换后立即生效且缓存失效

- **WHEN** 用户从 Mocha 切换到 Latte 后渲染曲目列表、浮层与播放器
- **THEN** 边框、选中行、文字与渐变使用 Latte 调色板颜色
- **AND** 不出现 Mocha 主题的缓存颜色

#### Scenario: 启动恢复与回退

- **WHEN** 设置中 `theme` 为 `latte` 时启动应用
- **THEN** 界面使用 Latte 调色板
- **WHEN** 设置中 `theme` 为未知值
- **THEN** 界面使用 Mocha 调色板且应用正常启动

#### Scenario: 无色终端保持纯文本

- **WHEN** 终端颜色配置为无色并切换主题
- **THEN** 渲染输出不包含任何 SGR 转义序列
