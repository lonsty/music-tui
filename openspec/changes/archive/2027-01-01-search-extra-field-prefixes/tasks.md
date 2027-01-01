# Tasks

- [x] 1.1 `internal/library/search.go`：新增 `SearchFieldPath` / `SearchFieldTrackNumber`、`p:`/`n:` 解析与匹配分支
- [x] 1.2 `internal/tui/search.go` 字段别名补充；i18n 中英文 `action_search` / `search_placeholder` 补充 `p:` / `n:`
- [x] 2.1 测试：`internal/library/search_test.go` 覆盖 `p:`、`n:`、大小写、与 `-` 排除/AND/引号组合；`internal/tui/search_test.go` 前缀表更新；CLI 测试（`--search "p:..."`、`--list-tracks --query "n:12"`）
- [x] 2.2 全量门禁：gofmt / go generate / go build / go vet / go test / go test -race / golangci-lint / golden 更新（帮助文案变化）
- [x] 3.1 更新 README 搜索过滤说明与生成块；归档规格（library-browsing / cli-launcher）；CHANGELOG 条目；`openspec validate --all --strict`
