# Tasks

- [x] 实现 `TrackMatchPlan` 并让 `TrackMatchesTokensPlays` 复用；TUI/CLI 热循环改
      为循环外建计划。
- [x] 微调 `ContainsFoldPre` ASCII 快路径。
- [x] 新增等价性回归测试（全字段前缀 / 否定 / 短语 / k: r: y: d: 区间 / 空标题 /
      非 ASCII）。
- [x] 运行 `BenchmarkSelectTrackIndices10K`、`BenchmarkApplyFilter10K` 对比前后数据。
- [x] 全套门禁 + `openspec validate --all --strict`。
