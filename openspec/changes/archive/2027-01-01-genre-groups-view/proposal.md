## Why

本地曲库目前只有 Tracks / Albums / Artists 三种浏览维度，按曲风浏览只能依赖搜索 `g:` 前缀或排序。成熟音乐库管理器（MusicBee、foobar2000、Apple Music）通常在分组浏览中提供曲风分组。曲库已存储每首曲目的 `Genre` 标签，新增 Genres 分组视图零额外存储成本，并与专辑/艺术家分组共享下钻、整组入队、播放、收藏与导出等全部能力。

## What Changes

- 新增 `libraryViewGenres` 浏览层级与键位 `0`（ActionID `library.view_genres`）：分组键为清理后的曲风标签（大小写不敏感合并，空值归为“未知曲风”），只按当前格式偏好与仅收藏筛选过滤曲目。
- Genres 分组视图复用专辑/艺术家分组视图的渲染与控制逻辑：下钻进入该曲风曲目列表、`P` 整组播放、`S` 整组随机播放、`I` / `H` 整组入队、`a` 整组加入歌单、`L` 整组切换收藏、`w` / `W` 导出 M3U、`/` 搜索后回归、`F` 仅收藏筛选、`c` 跳到正在播放、`y` 复制曲目路径、`i` 曲目信息。
- `o` 循环视图顺序变为 Tracks → Albums → Artists → Genres → Tracks。
- 新增 i18n 标签（`library_view_genres`、`action_view_genres`）、图标 `iconGenre`、README 功能行与键位说明。

## Capabilities

- `library-browsing`：本地曲库新增 Genres 分组浏览层级。
- `keybinding-system`：新增 `library.view_genres` 键位。

## Non-Goals

- 不新增按曲风持久化筛选状态；不修改 CLI 分组导出（`--export-albums` 等保持不变）。

## Impact

- `internal/tui/model.go`、`state.go`、`groups.go`、`render_tab_groups.go`、`context_local.go`、`actions_playlist.go`、`keys.go`、`keymap.go`、`keymap_display.go`、`icons.go`、`i18n.go`、测试、`README.md`。
