# UI color themes (Catppuccin flavors)

## Why

界面配色写死为 Catppuccin Mocha 一套深色调色板。浅色终端用户（或偏好 Frappé / Macchiato 的用户）无法选择配色，而成熟音乐播放器（ncmpcpp 主题、spotify-tui 配色、yazi flavor）普遍提供多套配色主题。Catppuccin 官方提供 Mocha、Macchiato、Frappé、Latte 四套同构调色板，可直接以相同色位映射接入，无需改动任何渲染逻辑。

## What Changes

- 调色板常量改为可在运行时切换的调色板变量；新增 `theme` 设置（`mocha` 默认、`macchiato`、`frappe`、`latte`），设置面板在「图标风格」之后新增「主题」字段，确认动作循环切换并立即持久化，状态栏显示 `Theme: <名称>` 瞬态提示。
- 切换主题后所有界面颜色（边框、选中行、文字、浮层、状态栏、渐变、歌词装饰线、进度条、封面占位框）立即按新调色板渲染；渲染缓存键并入主题，旧主题的缓存输出不会复用；进度条模型按新主题渐变重建。
- 启动时从设置恢复主题（缺失或未知值回退 Mocha），退出会话保存当前主题；README 设置与渐变说明、CHANGELOG。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `settings-session`：新增界面主题设置行为要求。

## Impact

`internal/tui`（调色板与主题函数、设置面板、启动/会话保存、进度条、测试）、`internal/store`（主题设置键）、README、CHANGELOG。

## Non-Goals

- 不支持自定义十六进制配色或用户主题文件。
- 不改变无色（Ascii）终端输出（仍为纯文本无 SGR）。
- 不新增 CLI 主题标志（设置键可通过 `--set-setting theme=...` 写入）。
