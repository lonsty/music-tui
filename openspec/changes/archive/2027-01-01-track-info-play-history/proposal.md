# Proposal: track-info-play-history

## Why

曲目信息浮层（`i`）当前只显示累计播放次数与最近一次播放时间，用户想了解「这首歌我从什么时候开始听、最近几次什么时候播放过」时需要切到最近播放（`5`）浮层再搜索。成熟播放器（MusicBee 的 Track Info、foobar2000 的 Playback Statistics 组件）在曲目信息里给出首播时间与最近若干次播放记录。数据已持久化在 `play_history`（按播放时间去重保留最近 200 条）与 `play_log`（追加不可变）中，额外展示零存储成本。

## What Changes

- `store` 新增 `TrackPlayHistory(trackID string, limit int) ([]time.Time, error)`：从 `play_log` 逆序读取该曲目最近的播放时间戳（最多 limit 条，limit<=0 默认 5）；无记录返回 nil。
- TUI 曲目信息浮层（`i`）在已有 `Played` / `Last played` 行之后新增：
  - `First played`（首播时间）：从 `play_log` 取最早一条的绝对时间戳；
  - `Recent plays`（最近播放）：最多列出最近 5 次播放的绝对时间（每行一条，按时间倒序，带序号或逗号分隔的单行）。
  统计数据异步加载失败时静默省略这些行（与现有 `infoStats` 行为一致）。
- CLI `--track-info` 文本与 `--track-info-json` 同步输出首播时间与最近播放时间列表（JSON 增加 `first_played_at` 与 `recent_plays` 数组；文本增加 `First played` 与 `Recent plays` 行，空值省略/空数组）。
- 文档：README 播放统计功能行说明曲目信息展示首播与最近播放；CHANGELOG。
- 规格：`library-browsing` 曲目信息展示统计需求补充首播 / 最近播放；`playback-history` 说明按曲目查询播放历史时间戳；`cli-launcher` 单曲信息文本与 JSON 命令行补充首播 / 最近播放字段。

## Capabilities

- `library-browsing`：曲目信息浮层展示首播时间与最近播放时间。
- `playback-history`：按曲目查询最近播放时间与首播时间。
- `cli-launcher`：`--track-info` 与 `--track-info-json` 输出首播与最近播放。

## Non-Goals

- 不新增浮层或键位；不改变 `play_log` 追加语义与清理命令。
- 不展示收听时长单独统计（现有收听统计浮层负责）。
- 不改变 `--top-played` / `--history` 输出。

## Impact

- `internal/store/history.go`、`internal/tui/recent.go`、`internal/tui/model.go`、`internal/tui/update.go`、`internal/tui/state.go`、`internal/tui/render_overlays.go`、`internal/tui/i18n.go`、`cmd/music-tui/cli_library.go`、`README.md`、测试与规格。
