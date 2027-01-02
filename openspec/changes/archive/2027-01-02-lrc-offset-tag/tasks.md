# Tasks

## 1. 解析器

- [x] 在 `internal/lyrics/lrc.go` 新增 `parseLRCOffsetMs`、`lrcOffsetLine`（识别
      `[offset:...]` 行）并在 `parseLRCReader` 中收集最后一个有效值。
- [x] 排序后在返回前应用偏移：正值提前（时间戳减）、负值延后（时间戳加），负
      时间戳夹紧到 0；超过 ±24h 夹紧。
- [x] 更新 `parseLRC` 的注释文档。

## 2. 测试

- [x] `internal/lyrics/lrc_test.go`：正偏移、负偏移、零偏移、多行多时间戳、
      QQ 逐字、Enhanced、大小写/空白容忍、非法值忽略、重复标签取最后、夹紧到 0
      后全为 0 视作纯文本、纯文本回退不受影响、offset 行不产生文本行。
- [x] `internal/lyrics/parser_edge_test.go`：`parseLRCOffsetMs` 边界表（空、
      `+`、`-`、`abc`、小数、超大值）。
- [x] `internal/lyrics/online` 若已有 lrclib 转换测试，补一条含 `[offset:]` 的
      `lrcLibRespToLines` 用例。
- [x] 验证：`go test ./internal/lyrics/... -count=1`。

## 3. 规格与文档

- [x] `openspec/specs/lyrics-providers/spec.md` MODIFIED「歌词格式解析」增加
      LRC offset 标签要求与场景。
- [x] `README.md` 歌词章节补充 `[offset:±ms]` 说明；`CHANGELOG.md` 添加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive lrc-offset-tag -y` → `openspec validate --all --strict`。
