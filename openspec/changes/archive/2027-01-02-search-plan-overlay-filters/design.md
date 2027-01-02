# Design

## 现状

- `selectTrackIndicesWithStats` 已按帧编译 `library.NewTrackMatchPlan`。
- 浮层过滤（`rebuildQueueVisibleFilter` → `queueMatches` → `matchTrackQueryInStats`；
  `rebuildRecentFiltered` → `recentMatches`；`rebuildTopPlayedFiltered` →
  `topPlayedMatches`；`duplicatesGroupMatches`）每次逐曲目调用
  `library.MatchTrackQueryPlays`，内部 `TokenizeSearch` + `TokenASCIIFlags` +
  `TrackMatchesTokensPlays` 全量重做，每个候选都分配 token 切片。
- `queueMatches` / `recentMatches` / `topPlayedMatches` 在渲染或测试中也会单独调用，
  需要保持原签名。

## 方案

在 `internal/tui/search.go`：

```go
// compileTrackQuery compiles raw once for scanning many candidate tracks.
// A nil plan matches every track (empty query); otherwise the plan is built
// with the same tokenisation and ASCII flags as selectTrackIndicesWithStats.
func compileTrackQuery(raw string) *library.TrackMatchPlan {
    tokens := tokenizeSearch(raw)
    if len(tokens) == 0 {
        return nil
    }
    return library.NewTrackMatchPlan(tokens, tokenASCIIFlags(tokens))
}

// planMatchesTrack reports whether t satisfies a compiled plan with plays
// consulted by k: tokens.  A nil plan matches everything.
func (a *App) planMatchesTrack(plan *library.TrackMatchPlan, t library.Track) bool {
    return plan.MatchPlays(t, searchPlayCount(a.playCounts, t.ID))
}
```

各调用点：

1. `rebuildQueueVisibleFilter`：在循环前 `plan := compileTrackQuery(a.qQuery)`，
   `queueEntryVisibleWithPlan(id, plan)` 使用计划；`queueEntryVisible(id)` 保留为
   单曲入口（编译一次后委托）。
2. `rebuildRecentFiltered`：一次 `plan := compileTrackQuery(a.rQuery)`，循环中
   `planMatchesTrack(plan, a.recentTracks[i])`；`recentMatches(idx, raw)` 保留签名
   （供测试/其他路径）但走 `compileTrackQuery`。
3. `rebuildTopPlayedFiltered`：同 recent。
4. `rebuildDuplicatesDisplay`：循环前编译一次 `plan`，`duplicatesGroupVisibleWithPlan`。

空查询时 `compileTrackQuery` 返回 nil，`MatchPlays` 对 nil 计划返回 true，因此过滤
条件判断保持不变（`a.qQuery != ""` 等守卫仍在，避免为未启用搜索重建）。

## 等价性

`NewTrackMatchPlan(...).MatchPlays(t, plays)` 与旧实现
`TrackMatchesTokensPlays(t, tokens, ascii, plays)` 在 r700 已有逐字段等价测试
（`TestTrackMatchPlanMatchesLegacy`）。本变更复用同一编译入口，不引入新的语义。

## 文档职责

纯实现优化，不改变行为契约；`proposal.md` 说明 `skip_specs: true`，无需改
`openspec/specs/`、README 或 CHANGELOG 之外的文档。基准数据记录在提交说明与
`tasks.md`。
