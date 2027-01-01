## 1. 队列实时持久化

- [x] 1.1 新增/调整 `persistQueue` 并在所有队列与跳过标记变更路径调用（含撤销）。
- [x] 1.2 测试：队列各操作后 `queue_ids` / `queue_skipped` 立即反映最新状态；空队列写入空值。
- [x] 1.3 验证：`go build ./... && go test ./internal/tui -count=1`。

## 2. 歌词偏移步长设置

- [x] 2.1 store 键、`lyrics_offset.go` 预设/解析/循环/标签/原子状态、全局恢复与保存、设置面板字段、i18n 中英文。
- [x] 2.2 测试：循环、解析夹紧、`[`/`]` 与全屏键使用新步长、设置面板导航与搜索、重启恢复。
- [x] 2.3 验证：`go test ./internal/tui -count=1`。

## 3. CLI 会话摘要与文档

- [x] 3.1 `--session` / `--session-json` 输出歌词偏移步长，更新 `main_test.go` 期望输出与新增测试。
- [x] 3.2 更新 `ARCHITECTURE.md`、`README.md`、`CHANGELOG.md`。
- [x] 3.3 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`。
- [x] 3.4 `openspec validate queue-live-persist-and-lyrics-offset-step --strict` 通过并归档，`openspec validate --all --strict` 13/13。
