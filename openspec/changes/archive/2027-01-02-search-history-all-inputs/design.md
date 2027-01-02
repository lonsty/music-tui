# Design

## 问题

`handleSearchAction` 在最前面处理 `actionSearchHistPrev/Next/Delete`，而
`handleQueueSearchAction`、`handleRecentSearchAction`、`handleTopPlayedSearchAction`、
`handleDuplicatesSearchAction`、`handleListeningStatsSearchAction`、
`handleAddToPlaylistSearchAction`、`handlePlaylistSearchAction`、
`handlePlaylistListSearchAction`、`handleHelpSearchAction`、`handleSettingsSearchAction`
都只处理 `actionSearchPlay/Cancel` 与导航，其余键 `forwardToInput(msg,
[]Scope{scopeInputSearch})`：`forwardToInput` 直接调用
`searchInput.Update(msg)`，而 `Ctrl+P/N/X` 是注册表动作键，不会进入文本输入，
所以浮层搜索里三种历史键均无效。

## 方案

在 `keys_search.go` 增加一个共享助手：

```go
// handleSearchHistoryAction handles the shared query-history keys for any
// search input scope.
func (a *App) handleSearchHistoryAction(action ActionID) {
    switch action {
    case actionSearchHistPrev:
        a.searchHistoryStep(true)
    case actionSearchHistNext:
        a.searchHistoryStep(false)
    case actionSearchHistDelete:
        a.deleteSelectedSearchHistory()
    }
}
```

各浮层搜索处理器在 `switch action` 开头加入共享分支：

```go
case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
    a.handleSearchHistoryAction(action)
    return nil
```

帮助/设置处理器同理，它们不调用 `forwardToInput`，需要显式接入。
`searchHistoryStep` 已经调用 `applySearchInputValue()`，它会按当前 `activeOvl` 重算
对应浮层的过滤并保持可见，因此无需额外处理。

`handleSearchAction` 保留现有分支（或改为调用同一助手）。README 搜索特性行为
描述补充「浮层搜索同样可用」。帮助浮层搜索文字过滤依赖 `helpQuery`，设置搜索
依赖 `settingsQuery`，`applySearchInputValue` 已分发到两者。

## 文档职责

契约写入 `openspec/specs/library-browsing/spec.md`（查询历史需求扩展一行可用范围）；
README 搜索行与 CHANGELOG。
