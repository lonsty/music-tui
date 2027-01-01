# Proposal: search-extra-field-prefixes

## Why

共享搜索分词器当前只认识 `s:`（艺术家）、`a:`（专辑）、`t:`（标题）、`f:`（格式）、`g:`（流派）、`y:`（年份）六个字段前缀。成熟音乐库检索（如 foobar2000、MusicBee 的查询语法）通常还能直接按专辑艺术家、曲目编号、文件路径等字段限定。用户已经能按 `s:` 搜索专辑艺术家，但无法只按原始专辑艺术家标签检索（`s:` 同时命中 `Artist` 与 `AlbumArtist`），也无法按路径或曲目编号定位。TUI 与全部 CLI 搜索模式共用同一分词器，增加两个低歧义字段前缀（`p:` 路径、`n:` 曲目编号）即可让 TUI 搜索、浮层过滤、歌单添加面板与 CLI `--search`、`--query` 系列模式一致受益。

## What Changes

- `library.SearchField` 新增 `SearchFieldPath`（前缀 `p:`）与 `SearchFieldTrackNumber`（前缀 `n:`）；`ParseSearchQuery` / `TokenizeSearch` 识别这两个前缀，大小写不敏感，未知前缀仍按字面文本处理。
- `TrackMatchesQueryPre` 增加对应分支：`p:` 对曲目路径做大小写不敏感子串匹配（多平台路径统一按 `/` 与 `\` 归一化后匹配？不改变已有字段行为）；`n:` 对曲目编号（如 `3`、`3/12`）做子串匹配，输入为纯数字时也匹配规范化后的数字部分。
- 搜索占位符与帮助文案（i18n 中英文）补充 `p:` 与 `n:` 说明。
- 同步文档：`README.md` 搜索过滤行与帮助生成块（`go generate ./...`）。
- 规格增量：`library-browsing` 搜索语义统一需求增补两个前缀与场景；`cli-launcher` 曲库搜索命令行需求说明前缀集合已扩展（如与现有「字段前缀」措辞一致则仅补充场景）。

## Capabilities

- `library-browsing`：搜索语义统一（MODIFIED）增加 `p:` 与 `n:` 字段前缀与场景。
- `cli-launcher`：曲库搜索命令行（MODIFIED）补充可按路径与曲目编号前缀检索的场景。

## Non-Goals

- 不新增其他前缀（如年份范围、时长范围、评分），不改变引号短语、`-` 排除、AND 组合与子串匹配规则。
- 不改变歌单列表 / 设置列表 / 歌词偏移列表等仅按名称、键值、路径子串匹配的过滤面（它们剥离任意已知前缀为词干，新增前缀自动被剥离但不对应字段）。
- 不改变搜索历史存储格式。
- 不改变 TUI 布局与已有键位。

## Impact

- `internal/library/search.go`、`internal/tui/search.go`（字段别名）、`internal/tui/i18n.go`、`README.md` 及测试。
