## MODIFIED Requirements

### Requirement: 会话状态命令行

命令行 SHALL 支持 `--session`：打开本地数据库后打印已保存的播放会话摘要，逐行输出 `Last track: <艺术家 - 标题> (<路径>)`（未保存曲目或曲目已不在曲库时为 `Last track: -`）、`Position: H:MM:SS`、`Was playing: yes|no`、`Volume: <数值>`（未保存音量为 `-`）、`Play mode: <数字>`、`Lo-fi: <数字>`、`Chip options: <值或->` 与 `Queue: N tracks`（持久化队列条目数），退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 无保存会话

- **WHEN** 设置中没有任何会话字段，用户运行 `music-tui --session`
- **THEN** 输出包含 `Last track: -`、`Volume: -` 与 `Queue: 0 tracks` 并退出 0

#### Scenario: 打印已保存会话

- **WHEN** 设置含 `last_track_id`（对应曲目 a，艺术家 X，标题 Alpha）、`last_position_ms` 为 65000、`was_playing` 为 `yes`、`volume` 为 `0.8`，用户运行 `--session`
- **THEN** 输出包含 `Last track: X - Alpha (/m/a.mp3)`、`Position: 0:01:05`、`Was playing: yes` 与 `Volume: 0.8`

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--session` 与 `--session-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

#### Scenario: 输出本地浏览层级

- **WHEN** 设置含 `Local view: genres` 对应的 `local_view=genres` 且用户运行 `music-tui --session`
- **THEN** 输出 `Local view: genres`
- **WHEN** 未保存 `local_view` 或值非法
- **THEN** 输出 `Local view: tracks`

### Requirement: 会话状态 JSON 命令行

命令行 SHALL 支持 `--session-json`：输出一个 JSON 对象，含 `last_track_id`（字符串）、`last_track`（`{id, artist, title, path}` 或未保存 / 曲目不在曲库时为 `null`）、`position_ms`（整数）、`was_playing`（布尔）、`volume`（数字或未保存时为 `null`）、`play_mode`（整数）、`retro_idx`（整数）、`chip8_options`（字符串）、`queue_count`（整数）与 `local_view`（`tracks` / `albums` / `artists` / `genres`，未保存或非法时为 `tracks`）。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出会话 JSON

- **WHEN** 设置含曲目 a 的会话字段且曲目仍在曲库，用户运行 `music-tui --session-json`
- **THEN** 输出可解析的 JSON 对象，`last_track` 为含 id、artist、title、path 的对象，`was_playing` 为布尔值
- **AND** 未保存音量时 `volume` 为 `null`，未保存曲目时 `last_track` 为 `null`

#### Scenario: 输出本地浏览层级

- **WHEN** 设置含 `local_view=artists` 时用户运行 `music-tui --session-json`
- **THEN** `local_view` 为 `artists`
- **WHEN** 未保存 `local_view` 或值非法
- **THEN** `local_view` 为 `tracks`
