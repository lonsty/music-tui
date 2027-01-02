# Tasks

## 1. 几何记录基础设施

- [x] `internal/tui/mouse_click.go` 新增 `sortChipHit` 类型、全局映射（action → desc action）与 `handleSortChipClick(x, y, button)`；`handleLeftClick` 在页脚/状态栏芯片与数据行命中之前调用；`handleMouse` 右键先尝试排序芯片命中。
- [x] `internal/tui/app.go` / `render.go` 新增 `frameSortHits`、`sortChipRel` 字段与每帧重置；`renderScrollableOverlayLazy` 直接把标题行芯片相对坐标换算为终端坐标（裁剪、未使用标记与页脚芯片一致）。

## 2. 各列表与浮层记录

- [x] `renderSharedTrackList`（本地曲库与歌单曲目上下文）、`renderPlaylistListLevel` 记录头部排序芯片矩形（仅实际渲染时）。
- [x] 队列 / 最近播放 / 最常播放 / 重复曲目 / 添加到歌单浮层标题记录排序芯片矩形。

## 3. 文档、测试与验证

- [x] README 鼠标行与相关功能说明、CHANGELOG `[Unreleased]` 更新；`openspec validate clickable-sort-chips --strict`。
- [x] 新增 `internal/tui/sort_chip_click_test.go`：头部点击排序/右键倒序/持久化、浮层点击、窄宽度省略、搜索态、空白与标题文字忽略、Ascii 模式。
- [x] 运行 `gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`timeout 400 golangci-lint run ./...`；归档并 `openspec validate --all --strict`。
