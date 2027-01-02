# Design

- 本地空态已通过 `TrackListContext.EmptyHints` 渲染 `❮`,❯ Settings`；把
  `actionReload` 放在最前（`❮Ctrl+R❯ Reload library  ❮,❯ Settings`），只因
  `registry.bindingFor(actionReload)` 的短键为 `Ctrl+R`、标签为
  `Reload library`，无需新文案。
- 分组视图没有 TrackListContext，新增一个复用的小函数
  `emptyHintChipsLine(actions)` 组装 `❮key❯ label` 并以两个空格连接；空库分支
  用 `centerEmptyLines([]string{T("no_tracks_hint"), chips}, innerW, maxRows)`。
- 歌单 `EmptyHints` 由 `[]ActionID{actionPlaylistAddTrack}` 改为
  `[]ActionID{actionPlaylistAddTrack, actionReload}`（保留添加曲目在前）。
- 过滤空态（仅收藏 / 最近添加 / 搜索无结果）分支在 `EmptyHints` 之前返回，不显示
  reload chip，无需额外判断。
- 规格：在既有「过滤空态说明与清除提示」与「歌单曲目搜索」MODIFIED 需求中补充
  空库场景，保持所有既有 Scenario 名称不变。
