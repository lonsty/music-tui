# Tasks

## 1. 规格

- [x] `specs/keybinding-system/spec.md`：MODIFIED「帮助浮层内搜索」无匹配空态
      Scenario 名称保留并补充编辑搜索提示。
- [x] `specs/settings-session/spec.md`：MODIFIED「设置搜索」无匹配空态 Scenario
      名称保留并补充编辑搜索提示。

## 2. 实现

- [x] `internal/tui/i18n.go`：新增 `search_edit_hint` EN/ZH。
- [x] `internal/tui/render_overlays.go`：帮助与设置无匹配空态使用编辑搜索提示。

## 3. 测试

- [x] `internal/tui/search_edit_hint_test.go`：帮助/设置无匹配空态；其他无结果
      空态保持 Clear the filter + Esc。
- [x] `go test ./internal/tui -count=1`。

## 4. 文档与门禁

- [x] `README.md` 帮助搜索/设置搜索行更新；`CHANGELOG.md` `[Unreleased] ### Changed`
      追加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive explain-empty-query-states -y` →
      `openspec validate --all --strict`。
