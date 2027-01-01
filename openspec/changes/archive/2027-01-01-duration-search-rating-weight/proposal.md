# Duration search prefix and rating-aware weighted shuffle

## Why

曲目时长是常见筛选条件（foobar2000 查询语言有 `LENGTH GREATER 3:00`、MusicBee 支持时长范围），但共享搜索目前没有按播放时长匹配的前缀，无法查找"超过 5 分钟的曲目"或"短于 2:30 的曲目"。同时 0–5 星评分已经存在于曲库、排序与评分搜索中，但加权随机播放模式（`1 + 播放次数 + 3 × 收藏`）尚未把评分计入权重，用户打的高星曲目不会被更频繁地抽到。

## What Changes

- 共享搜索分词器新增 `d:` 时长前缀：`d:N`（秒）、`d:m:ss`、`d:h:mm:ss`，支持 `>=`、`>`、`<=`、`<` 比较（省略为 `=`）；时长未知（0）按 0 参与比较；格式非法（非数字、秒/分越界、超过三段）不匹配任何曲目；`-d:...` 表示排除。本地库、歌单、分组下钻、各浮层、添加面板与 CLI 查询同语义；搜索帮助与占位符列出 `d: 时长` / `d: duration`。
- 加权随机播放模式的权重改为 `1 + 累计播放次数 + 3 × 是否收藏 + 2 × 评分`（评分为 0–5，未评分为 0）；评分实时从曲库行读取，评分变更后下一次抽取立即生效。
- README 搜索与多播放模式功能说明、生成的帮助快照与 CHANGELOG。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `library-browsing`：搜索语义统一加入 `d:` 时长前缀与对应场景。
- `playback-control`：加权随机播放模式权重计入评分。

## Impact

`internal/library`（搜索解析与匹配）、`internal/tui`（帮助文案、加权权重、测试、golden 帮助快照）、`cmd/music-tui`（CLI 搜索测试）、README、CHANGELOG；不涉及存储迁移。

## Non-Goals

- 不新增 CLI 标志或 TUI 键位。
- 不做时长过滤的独立面板或范围 `a..b` 语法。
- 不改变评分排序、评分搜索 `r:` 或其它播放模式的既有行为。
