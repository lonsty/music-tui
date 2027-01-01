# Design: duration-search-rating-weight

## 时长前缀解析

`ParseSearchQuery` 在 `r:` 之后识别 `d:` → `SearchFieldDuration`。匹配函数 `durationMatches(d time.Duration, q string) bool` 与 `ratingMatches` 结构一致：先用 `>=`、`<=`、`>`、`<` 前缀拆出比较运算符（缺省 `=`），剩余部分按 `:` 分段解析为秒数：

- `N`：纯数字秒；
- `m:ss`：分钟 + 秒（秒 < 60）；
- `h:mm:ss`：小时 + 分 + 秒（分、秒 < 60）。

各段必须非空且全为数字；段数超过 3、秒或分越界、解析溢出都返回不匹配。比较对象是 `Track.Duration`，未知时长（0）按 0 参与比较，与 `r:` 把未评分按 0 处理一致。`d:` 裸前缀沿用现有分词器的"前缀携带到下一词项"规则，`d:>` 等残缺词项不匹配任何曲目。

## 加权随机评分加成

`trackWeight(id)` 通过 `a.trackByID(id)` 读取曲库行评分（`library.NormalizeRating` 截断到 0–5），在收藏加成之后追加 `2 × 评分`：5 星曲目权重 +10。无需额外加载：评分就在 `a.tracks` 的 `Track` 上，评分变更通过 `applyRatingChanged` 更新内存行后下一次 `weightedPickPos` 立即使用新权重。播放统计与收藏集合未加载时它们的加成按 0，评分加成仍生效。

## 文档与文案

`action_search` 与 `search_placeholder` 的中英文案追加 `d: duration` / `d: 时长`，帮助浮层 golden 通过 `-update-golden` 重新生成。README 搜索行补充 `d:` 语义，多播放模式行更新权重公式；规格更新 `搜索语义统一` 与 `加权随机播放模式`。
