# Design: fullscreen-rating

## 目标解析

`rateTarget()` 现有顺序为「信息浮层 → `likeTarget()`」。新增一条：当 `activeOvl == overlayNone` 且 `currentView == viewFullscreen` 时返回 `a.currentTrack`。放在浮层判断之后、`likeTarget()` 之前，使全屏之上打开的队列 / 最近等浮层仍以各自光标曲目为目标（作用域解析优先级与现有 `activeScopes()` 一致），而纯全屏视图以正在播放曲目为目标。无当前曲目返回 nil，`handleRateAction` 返回 nil 命令（静默）。

## 状态同步

`applyRatingChanged` 在更新 `a.tracks` 对应行之外，若 `a.currentTrack != nil && a.currentTrack.ID == id` 同步写入 `a.currentTrack.Rating = rating`，让全屏播放器与信息浮层读取到最新星级（`currentTrack` 可能是来自播放命令的独立副本）。写入、状态栏提示与评分排序重排沿用 `cmdSetRating` / `ratingChangedMsg` 既有流程，无需新消息类型。

## 渲染

`render_player_full.go` 有两个路径：`buildFullPlayerContentDirect`（TrueColor / Ascii 快速路径）与 `buildFullPlayerContentLegacy`（兜底），两者必须逐字节一致（`TestBuildFullPlayerContentMatchesLegacy`）。新增 `currentTrackRating()` 返回归一化后的当前曲目评分；大于 0 时在专辑行下方插入一行 `centerLines(ratingStars(r), w, yellow, false)`，`belowRows` 由 9 变为 10（封面可用行高相应减 1），direct 路径的 `Grow` 预留行数同步加 1。评分 0 时布局与现状完全一致，既有 golden 快照不变。

## 收藏（`L`）

全屏播放器里 `libary.like` 的目标同样是 `currentTrack`：`likeTarget()` 在「无浮层且全屏」时优先返回 `currentTrack`。同时修正 `globalAction` 的 `actionLike` 分支：歌单列表整单收藏仅在 `currentView == viewNormal` 时生效，否则 `activeTab == tabPlaylist && depth == playlistDepthList` 在全屏下会误把整个歌单加入或移出收藏。收藏结果经既有 `favoriteChangedMsg` 更新 `a.isFavorite`，全屏控制条的心形图标与控制条右侧心形立即刷新。

## 收藏（`L`）

全屏播放器里 `library.like` 的目标同样是 `currentTrack`：`likeTarget()` 在「无浮层且全屏」时优先返回 `currentTrack`。同时修正 `globalAction` 的 `actionLike` 分支：歌单列表整单收藏仅在 `currentView == viewNormal` 时生效，否则 `activeTab == tabPlaylist && depth == playlistDepthList` 在全屏下会误把整个歌单加入或移出收藏。收藏结果经既有 `favoriteChangedMsg` 更新 `a.isFavorite`，全屏控制条的心形图标立即刷新。

## 键位与提示

`actionRate` 与 `actionLike` 绑定的作用域列表追加 `scopeFullscreen`；README 生成表与帮助浮层「当前上下文」全屏分组自动出现 `v` 与 `L`。中英文 `action_rate` 文案已存在，无需新增 i18n 键。
