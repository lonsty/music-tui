# Design: rating-sort-and-search

## 浮层评分排序

`recentSortOrder` 与 `topPlayedSortOrder` 在曲风之后各新增一个评分枚举值（默认项仍分别是最新在前与播放次数降序），`O` 循环次数相应加一。共享比较器 `compareTracksByRating(a, b, desc)`：两者都未评分返回 0；仅一方未评分时未评分排后；都已评分时默认高分在前、`desc` 时低分在前。`applyRecentSort` / `applyTopPlayedSort` 对评分项走该比较器并跳过统一的反转步骤，因此倒序时未评分依然保持在末尾（与曲库 `rating` 排序一致）。其余字段行为不变。

## CLI 历史排序字段

`--sort-by-field rating` 在 `validHistorySortField`、帮助文本与 `--completion` 的 `sort-by-field` 候选中加入。`sortHistoryEntries` / `sortTopPlayedEntries` 在字段为 `rating` 时改用与 TUI 相同的比较器并忽略外层整体反转，非评分字段继续沿用稳定排序加 `reverseIfSortDesc`。

## 评分搜索前缀

`library.SearchFieldRating` 在 `ParseSearchQuery` 中识别 `r:`。`TrackMatchesQueryPre` 解析词干：可选的比较符 `>=`、`>`、`<=`、`<`（缺省为 `=`）加数字；数字非数字或比较符不完整时视为不匹配（但 `-r:<非法>` 作为排除项会匹配所有曲目，与 `-c:` 等未知前缀的一致性无关，单独处理为按字面不命中）。评分值截断到 0–5 后比较。大小写不敏感与 `-` 否定由既有分词器统一处理，因此 TUI 与 CLI 所有共享搜索表面自动获得该前缀。

## 文档职责

行为契约写入 `openspec/specs/`；README 搜索行与快捷键生成表由 `go generate` 更新；CHANGELOG 记录。
