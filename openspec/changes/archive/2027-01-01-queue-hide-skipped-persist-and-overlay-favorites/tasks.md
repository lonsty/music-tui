## 1. 队列隐藏跳过持久化

- [x] 1.1 新增 `queue_hide_skipped` 键、启动恢复、切换 / 清除写回。
- [x] 1.2 测试：切换、Esc、级联清除写回，重启恢复并重建过滤视图。
- [x] 1.3 验证：`go build ./... && go test ./internal/tui -run 'TestQueue.*Hide|TestQueue.*Filter' -count=1`。

## 2. 浮层仅收藏筛选

- [x] 2.1 状态字段、过滤判定、`F` 键位作用域、`Esc` 级联与关闭重置；收藏变更重算。
- [x] 2.2 标题标签与空态文案（中英文 i18n）。
- [x] 2.3 测试：四个浮层的开关、与搜索 / 时间窗口叠加、标题标签、空态、`Esc` 级联、关闭重置、收藏变更重算。
- [x] 2.4 验证：`go test ./internal/tui -count=1`。

## 3. 文档与门禁

- [x] 3.1 更新 README 功能表、CHANGELOG；`go generate ./...` 与 golden 快照（新键位绑定会改帮助与 README 表）。
- [x] 3.2 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`。
- [x] 3.3 `openspec validate queue-hide-skipped-persist-and-overlay-favorites --strict` 通过并归档，`openspec validate --all --strict` 13/13。
