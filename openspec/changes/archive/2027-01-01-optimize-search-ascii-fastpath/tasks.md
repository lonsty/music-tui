# Tasks

- [x] 1.1 `internal/library/search.go`：`ContainsFoldPre` 改为单次扫描 ASCII 快路径，非 ASCII 才回退 `strings.ToLower`
- [x] 2.1 测试：`ContainsFold` / `ContainsFoldPre` 与参考实现等价表格（ASCII、非 ASCII、边界）；`internal/library/bench_test.go` 基准
- [x] 2.2 基准对比 `BenchmarkApplyFilter10K/Prefix`、`BenchmarkSelectTrackIndices10K/Title`、`BenchmarkUpdateKey10K` ns/op 与 allocs/op；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档变更（无行为规格修改）；CHANGELOG 性能条目；`openspec validate --all --strict`
