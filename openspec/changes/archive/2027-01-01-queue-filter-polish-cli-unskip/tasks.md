# Tasks

## 阶段 1：队列隐藏跳过视图提示

- [x] 在 `internal/tui/i18n.go` 增加 `queue_hidden_chip` 与 `queue_hide_skipped_empty`（EN/ZH）。
- [x] 实现隐藏计数芯片与全隐藏空态（`internal/tui/render_overlays.go`、`internal/tui/queue_skip.go`）。
- [x] 新增测试：芯片显示/隐藏、Ascii 纯文本、窄终端省略、全隐藏空态与搜索叠加空态。
- [x] 验证：`go test ./internal/tui -run 'Queue|Overlay' -count=1`。

## 阶段 2：CLI 批量取消跳过

- [x] 重构 `runQueueSkip` 为结构体参数并实现 `--queue-unskip-playlist` / `--queue-unskip-search`。
- [x] 更新 `cmd/music-tui/cli_args.go`（旗标、校验、冲突、帮助）、`main.go` 调用与既有测试调用点。
- [x] 新增测试：按歌单取消、按搜索取消、与 skip 组合、未知歌单退出 1、空查询退出 2、dry-run。
- [x] 验证：`go test ./cmd/music-tui -count=1`。

## 阶段 3：文档、规格与门禁

- [x] 更新 README 特性行与 CLI 表、CHANGELOG `[Unreleased]`。
- [x] 运行全套门禁：gofmt、build、vet、test、race（排除 internal/audio）、golangci-lint。
- [x] `openspec validate queue-filter-polish-cli-unskip --strict` → archive → `openspec validate --all --strict`。
