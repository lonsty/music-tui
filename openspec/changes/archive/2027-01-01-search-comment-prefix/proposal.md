## Why

共享搜索分词器已为艺术家（`s:`）、专辑（`a:`）、标题（`t:`）、格式（`f:`）、流派（`g:`）、年份（`y:`）、路径（`p:`）与曲目编号（`n:`）提供字段前缀，但曲库中已存储的 `Comment` 标签没有搜索前缀，用户无法按备注（如录音版本、现场/录音室标记、翻唱说明）过滤。成熟音乐库管理器（foobar2000、MusicBee）均支持按备注字段检索。

## What Changes

- `library.SearchField` 新增 `SearchFieldComment`，`ParseSearchQuery` 识别 `c:`（大小写不敏感），`TrackMatchesQueryPre` 对清理后的 `Comment` 做大小写不敏感子串匹配。
- TUI 搜索帮助文案（`action_search`、`search_placeholder`）中英文均列出 `c:`。
- 该前缀自动作用于本地曲库、分组视图、歌单曲目、队列/最近播放/最常播放浮层、添加曲目面板与全部 CLI `--search` / `--query` 模式；`-c:` 排除词项按既有规则生效。
- README 搜索前缀列表与快捷键表（生成）更新；CHANGELOG。

## Capabilities

- `library-browsing`：搜索语义统一新增备注前缀 `c:`。

## Impact

- `internal/library/search.go`、`internal/tui/search.go`、`internal/tui/i18n.go`、README、测试与规格。
