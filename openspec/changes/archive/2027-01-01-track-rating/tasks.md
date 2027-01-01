# Tasks

## 1. 存储与曲库模型

- [x] 迁移 v11 为 `tracks` 增加 `rating` 列；`library.Track` 增加 `Rating`；`upsertTrackSQL` 更新子句保留评分
- [x] 各读取查询选取并扫描 `rating`；新增 `internal/store/rating.go`（`MaxTrackRating`、`NormalizeRating`、`SetTrackRating`、`SetTrackRatings`、`ClearTrackRatings`）
- [x] 验证：`go test ./internal/store ./internal/library -count=1`

## 2. 排序与 CLI

- [x] `library.SortOrderRating` 与比较逻辑；CLI `validSortByField`、帮助文本与补全候选加入 `rating`
- [x] CLI 评分标志 `--rate` / `--rate-search` / `--rate-playlist` / `--stars` / `--clear-ratings`（含 `--dry-run`、互斥校验与摘要输出）
- [x] `--track-info` 增加 `Rating: N/5` 行；`--track-info-json` 增加 `rating`
- [x] 验证：`go test ./cmd/music-tui ./internal/library -count=1`

## 3. TUI

- [x] 键位注册表 `library.rate`（`v`）与中英文文案；`cmdSetRating` / `ratingChangedMsg` 与目标解析
- [x] 曲目信息浮层 `Rating` 星级行；评分排序切换后的重排；排序标签 i18n
- [x] 新增 store / library / tui / cmd 测试并更新受影响的排序循环与生成表格断言
- [x] 验证：`go generate ./...`、`go test ./internal/tui ./cmd/music-tui -count=1`

## 4. 文档与归档

- [x] README 功能表与 CLI 表更新，重新 `go generate ./...`
- [x] 全套门禁：gofmt、go generate、build、vet、test、race（排除 audio）、golangci-lint
- [x] 归档变更、同步 CHANGELOG、`openspec validate --all --strict`
