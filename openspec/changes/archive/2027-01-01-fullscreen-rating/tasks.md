# Tasks

## 1. 键位与目标解析

- [x] `actionRate` 绑定追加 `scopeFullscreen`；`rateTarget()` 在全屏且无浮层时返回 `currentTrack`
- [x] `applyRatingChanged` 同步更新 `a.currentTrack.Rating`

## 2. 全屏星级渲染

- [x] `rating.go` 新增 `currentTrackRating()`；`render_player_full.go` 直接与 legacy 路径在评分 > 0 时于专辑行下方渲染星级行，`belowRows` 动态 +1
- [x] README 功能表与 CHANGELOG

## 3. 测试与门禁

- [x] `actionLike` 绑定追加 `scopeFullscreen`，`likeTarget()` 全屏返回 `currentTrack`，`actionLike` 歌单列表整单收藏分支限定在普通视图
- [x] 更新 `TestRateKeymapScopes`（全屏解析为 `library.rate`）并新增全屏按 `v` 循环评分、无当前曲目无操作、全屏星级渲染、窄宽度与全屏 `L` 收藏测试
- [x] `full_player_direct_test.go` 增加 `rated` 状态
- [x] 运行 gofmt / go generate / build / vet / test / race / golangci-lint，归档并校验
