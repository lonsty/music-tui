# Tasks

## 1. 主题调色板与派生状态

- [x] `render.go` 色位改为 `var`；新增 `theme.go`（四套 Catppuccin 调色板、`setTheme`、`ActiveTheme`、`parseTheme`、`themeKey`、`themeDisplayLabel`、派生样式重建）
- [x] `profileID()` 并入主题；进度条渐变使用当前调色板并在 `NewApp` 与主题切换时重建

## 2. 设置面板与持久化

- [x] `store.KeyTheme`；`applyGlobalPrefsMap` 与 `saveSession` 接入主题；设置面板新增主题字段与中英文案
- [x] 新增主题测试（循环切换、持久化、恢复、派生颜色与缓存失效、设置面板渲染）并更新设置导航测试

## 3. 文档与门禁

- [x] README 与 CHANGELOG、规格；gofmt / go generate / build / vet / test / race / golangci-lint，归档并校验
