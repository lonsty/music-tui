# Tasks

- [x] 新增 `compileTrackQuery` / `planMatchesTrack` 并在队列、最近播放、最常播放、重复曲目浮层过滤重建中循环外编译一次计划。
- [x] 新增等价性回归测试与 `BenchmarkQueueFilter200` 基准，记录前后数据。
- [x] 运行全套门禁 + `openspec validate` → archive。

## 基准（`BenchmarkQueueFilter200`，200 条队列，6 词查询 `blue -r:0 a:album 1 d:>=5s`）

- 旧逐条调用 `MatchTrackQueryPlays`：~297µs/op，104,245 B/op，1,915 allocs/op
- 共享编译计划 `rebuildQueueVisibleFilter`：~41µs/op，2,584 B/op，13 allocs/op
