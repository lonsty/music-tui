# Design: json-rating-field

## 统一字段

每个曲目级 JSON 结构体新增 `Rating int \`json:"rating"\``，取值为 `store.NormalizeRating(tr.Rating)`（越界值与 0 等价，未评分输出 0 而不是省略，便于 `jq '.rating'` 直接使用）。字段追加在各自结构体末尾（`--track-info-json` 已在前一轮加入），避免打乱既有 JSON 布局；除新增字段外输出与之前逐字节一致。

## 数据来源

所有列出曲目的查询（`AllTracks`、`GetPlaylistTracks`、`RecentTrackEntries`、`TopPlayedTracks` 等）自上一轮起已选取并扫描 `rating` 列，`library.Track.Rating` 直接可用，无需新增 store 查询或 JOIN。`--queue-json` 的缺失条目（只有 `id` 与 `missing`）和 `--session-json` 缺失曲目时的 `last_track: null` 保持原样。

## 测试策略

新增表驱动测试构造带评分的曲库，逐一调用各 `-json` 运行函数，解析 JSON 并断言 `rating` 值与未评分曲目的 0；既有测试中按结构体比较或全文字符串比较的用例随新增字段更新期望。文档同步 README 中对应 JSON 模式行的字段说明。
