# Design: stats-size-rating

## 文本 `--stats` 行序

`Tracks` → `Total size` → `Total duration` → `Formats` → `Playlists` → `Play history entries` → `Favorites` → `Play log entries` → `Rated` → `Rating distribution`。新行只追加或紧跟逻辑相邻行插入，既有行文本不变；测试中按子串或独立行断言新行。

`Total size` 使用 `library.FormatFileSize`（与 `--track-info` 的 `Size` 同一格式），保证不同输出口径一致。`Rating distribution` 固定从 5★ 到 0★，缺失档位显示 0，而不是省略，便于脚本按位置取值；星级字形沿用星号字符 `★`（文本输出非终端样式，无需图标集）。

## JSON 字段

`statsJSONResult` 新增 `Rated int \`json:"rated"\`` 与 `RatingDistribution map[string]int \`json:"rating_distribution"\``（键 `"0"`..`"5"` 全部存在）。`runStats` 与 `runStatsJSON` 共用一个小 helper 统计评分分布，避免两处口径漂移。

## 收听统计摘要

`--listening-stats` 与 `--listening-stats-json` 共用 `computeListeningStats`。文本模式在 `Total listening time:` 之后新增 `Tracks listened: <N>` 行：N 为当前查询与时间窗口下出现在播放日志中、且仍在曲库里的不同曲目数，由 `store.ListeningStatsTracks(rows, tracks, query)` 计算，与 `--listening-stats-export` 的曲目集合保持一致；空日志为 0。JSON 已有 `top_tracks` 等字段，保持不变。
