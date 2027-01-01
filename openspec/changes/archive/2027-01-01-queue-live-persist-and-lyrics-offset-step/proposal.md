## Why

1. 当前播放队列只在退出时写入 `queue_ids`（除最近的缺失置后动作外），TUI 其他队列变更（入队、移除、清空、移动、随机、排序、反转、去重、消费、撤销）在崩溃或强杀后丢失，与「持久化队列」语义不一致；命令行读到的 `queue_ids` 也可能滞后。
2. 歌词偏移调整步长固定为 0.5 秒，无法按用户习惯配置；与播放器其他步长（快退快进、音量）相比缺少设置面板字段与持久化。
3. `ARCHITECTURE.md` 非目标仍写「不提供鼠标点击/拖拽交互」，与实际已规格化的左键点击行为矛盾。

## What Changes

- TUI 在每次队列或跳过标记变更后立即把 `queue_ids` / `queue_skipped` 写入设置表（队列为空时写入空字符串清除）；退出时保存仍保留。
- 新增持久化设置 `lyrics_offset_step`（默认 500ms，范围 50..5000ms），设置面板新增 `Lyrics offset` / `歌词偏移步长` 字段在 0.1 / 0.25 / 0.5 / 1.0 / 2.0 秒之间循环，`[` / `]` 与全屏 `,` / `.` 使用该步长，状态栏显示新步长提示；会话摘要（`--session` / `--session-json`）报告当前步长。
- 修正 `ARCHITECTURE.md` 非目标中过时的鼠标描述。

## Capabilities

- 修改 `playback-queue`：队列变更实时持久化。
- 修改 `lyrics-playback`：歌词偏移步长可配置并持久化。
- 修改 `settings-session`：设置面板歌词偏移步长字段。
- 修改 `cli-launcher`：会话摘要包含歌词偏移步长。

## Impact

- 代码：`internal/tui/queue*.go`、`internal/tui/lyrics_offset.go`、`internal/tui/keys*.go`、`internal/tui/model.go`、`internal/tui/render_overlays.go`、`internal/tui/new_app.go`、`internal/tui/i18n.go`、`internal/tui/app.go`、`internal/store/settings_keys.go`、`cmd/music-tui/cli_history.go`。
- 文档：`README.md`、`CHANGELOG.md`、`ARCHITECTURE.md`。

## Non-Goals

- 不引入后台服务或额外数据库表。
- 不改变 CLI 队列写入模式的读写方式（仍直接读写 `queue_ids` / `queue_skipped`）。
- 不修改 `--lyrics-offset-add` 的毫秒语义。
