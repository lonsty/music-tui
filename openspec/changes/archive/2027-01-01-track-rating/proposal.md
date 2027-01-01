# Track rating（曲目评分）

## Why

个人曲库里「喜欢 / 收藏」只是二值标记，无法表达偏好强弱，也没有类似其他成熟音乐播放器（foobar2000、MusicBee、ncmpcpp + rating 扩展、Apple Music）的星级评分。用户希望给曲目打 0–5 星评分，并按评分排序、筛选高评分曲目，同时在 TUI 与命令行都能读写评分。

## What Changes

- 曲库持久化整数评分（0–5，默认 0）；增量重扫保留已有评分。
- 新增 TUI 动作 `library.rate` 绑定 `v`：在曲目列表、歌单曲目、分组视图、全屏外的各浮层与曲目信息浮层把目标曲目评分循环推进一档（0→1→2→3→4→5→0）并立即写库，状态栏显示当前星级；曲目信息浮层在已评分时显示 `Rating` 星级行。
- 共享排序循环在 `plays` 之后新增 `rating` 评分排序（已评分按星级从高到低，未评分排最后；倒序时已评分从低到高、未评分仍排最后），TUI 本地曲库 / 队列浮层 / 歌单曲目层与所有 CLI `--sort-by` 模式一致支持。
- CLI 新增 `--rate <路径>`（可重复）、`--rate-search <查询>`（可重复）、`--rate-playlist <名称>` 配合 `--stars <0-5>`，以及 `--clear-ratings`；`--track-info` 增加 `Rating: N/5` 行，`--track-info-json` 增加 `rating` 字段。
- 菜单与文档：README 功能表、快捷键表（由 `go generate` 生成）、CLI 表与 CHANGELOG。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `library-browsing`：新增曲目评分与评分排序行为要求。
- `keybinding-system`：新增 `library.rate` 键位。
- `cli-launcher`：新增评分命令行与评分排序字段，更新单曲信息文本 / JSON 输出。

## Impact

`internal/store`（迁移 11 与评分读写）、`internal/library`（Track 字段与排序）、`internal/tui`（动作、浮层、i18n、生成表格）、`cmd/music-tui`（参数解析、评分命令、track-info）、README、CHANGELOG。

## Non-Goals

- 不提供半星评分、不做评分自动计算（如按播放次数推断）。
- 不为评分新增独立数据库表，也不在曲目列表行内渲染星级列。
- 不修改收藏歌单语义、播放统计、播放队列与歌词行为。
