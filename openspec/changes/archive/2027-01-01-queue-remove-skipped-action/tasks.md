# Tasks

## 阶段 1：TUI 动作与键位

- [x] 增加 ActionID、键位绑定、undo kind 与 i18n 文案（EN/ZH）。
- [x] 实现 `removeQueueSkipped` 及其在 `handleQueueAction` 的分派。
- [x] 重新生成 README 快捷键表并更新 golden 帮助快照。
- [x] 新增测试：移除并持久化、撤销恢复跳过标记、无跳过条目无操作、过滤／隐藏视图下行为、键位解析。
- [x] 验证：`go test ./internal/tui -run 'Queue|Keymap|Golden' -count=1`。

## 阶段 2：CLI 模式

- [x] 增加 `--queue-remove-skipped` 旗标、校验、帮助与 `runQueueRemoveSkipped`。
- [x] 新增测试：移除并清空标记、无标记报告 0、dry-run、参数冲突、README CLI 表一致性。
- [x] 验证：`go test ./cmd/music-tui -count=1`。

## 阶段 3：文档与门禁

- [x] 更新 README 特性行与 CLI 表、CHANGELOG `[Unreleased]`。
- [x] 全套门禁：gofmt、build、vet、test、race（排除 internal/audio）、golangci-lint。
- [x] `openspec validate queue-remove-skipped-action --strict` → archive → `openspec validate --all --strict`。
