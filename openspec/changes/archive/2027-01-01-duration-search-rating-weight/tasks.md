# Tasks

## 1. 搜索时长前缀

- [x] `library.SearchFieldDuration` 与 `ParseSearchQuery` 的 `d:` 分支；`durationMatches` 比较解析与 `TrackMatchesQueryPre` 分派
- [x] `internal/tui/i18n.go` 搜索帮助与占位符追加 `d:`；重新生成 golden 帮助快照
- [x] library / tui / cmd 时长搜索测试

## 2. 加权随机评分加成

- [x] `trackWeight` 计入 `2 × 评分`；更新 weight 注释与加权随机测试

## 3. 文档与门禁

- [x] README 搜索与多播放模式说明、CHANGELOG
- [x] gofmt / go generate / build / vet / test / race / golangci-lint，归档并校验
