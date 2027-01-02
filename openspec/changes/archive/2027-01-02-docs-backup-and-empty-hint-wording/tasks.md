# Tasks

## 1. 规格

- [x] `specs/library-browsing/spec.md`：MODIFIED「过滤空态说明与清除提示」，保留
      全部既有 Scenario 名称，更新空库文案说明。

## 2. 实现

- [x] `internal/tui/i18n.go`：`no_tracks_hint` 中英文文案与 `Ctrl+R` chip 对齐。

## 3. 文档

- [x] `README.md`：数据存储小节补充备份、恢复、完整性检查与孤儿清理说明。
- [x] `CHANGELOG.md`：`[Unreleased] ### Changed` 追加条目。

## 4. 测试与门禁

- [x] `internal/tui/empty_state_reload_hint_test.go`：补充空库文案断言。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive docs-backup-and-empty-hint-wording -y` →
      `openspec validate --all --strict`。
