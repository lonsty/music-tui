# Design: ui-color-themes

## 调色板变量

`render.go` 中 26 个色位常量（`crust` … `rosewater`）改为包级 `var` 字符串。`theme.go` 定义四套 `themePalette`（Catppuccin Mocha / Macchiato / Frappé / Latte 的 26 个同色位值）与 `activeTheme`（`atomic.Int32`，模式与图标集一致）。`setTheme(t)` 写入当前主题并一次性刷新所有派生状态：

- 把当前调色板写入全部色位变量；
- 重建包级 `lipgloss.Style`（面板边框、选中行、封面占位框、浮层框）与 `overlayBorderGlyph` / `stylePanelBorderGlyph`；
- 重算 `gradientColors`、`gradientStops`、`lyricRuleStopsLeft/Right` 与进度条渐变端点 `progressRampA/B`。

所有渲染代码直接读取色位变量，因此无需逐处改动。

## 缓存失效

`profileID()` 返回 `colourProfile*4 + themeID` 的合成键；边框缓存、分隔线缓存、封面与居中缓存、静态标题缓存均以该值入键，切换主题后自然全部失效。`App.progressBar` 的 `progress.Model` 在创建时固化了渐变两端，因此切换主题与启动时都用当前 `blue`/`mauve` 重建 `progress.Model` 并重置 `progressFast`。

## 设置与持久化

`store.KeyTheme = "theme"`，值 `mocha` / `macchiato` / `frappe` / `latte`。`applyGlobalPrefsMap` 在恢复语言与图标集后应用主题；`saveSession` 写入当前主题。设置面板在图标集字段后新增 `settingsFieldTheme` 字段与 `settingsRowTheme` 行，确认时 `setTheme(next)`、保存设置、重建进度条、清空封面缓存并在状态栏显示 `theme_status`。`ActiveTheme` / `parseTheme` / `themeKey` / `themeDisplayLabel` 与图标集对应函数同构。

## 文档

README 设置面板行列出主题字段，渐变行说明四套主题；规格在 `settings-session` 新增界面主题设置要求；CHANGELOG 记录。
