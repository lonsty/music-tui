## MODIFIED Requirements

### Requirement: 歌词偏移调整

同步歌词下，触发 `lyrics.offset_earlier` SHALL 将歌词提前当前步长，触发 `lyrics.offset_later` SHALL 延后当前步长；步长默认 0.5 秒，由持久化设置 `lyrics_offset_step`（毫秒，缺失/非法回退 500ms，夹紧 50..5000ms）决定；范围限制在 ±30 秒；调整后当前高亮行立即更新。全屏歌词视图中 `,` 与 `.` SHALL 分别为两者的等效键；列表视图 SHALL 使用 `[` 与 `]`。

#### Scenario: 延后

- **WHEN** 用户触发 `lyrics.offset_later`
- **THEN** 歌词时间轴延后 500ms
- **AND** 当前高亮行按新偏移重新计算

#### Scenario: 边界

- **WHEN** 偏移已达 +30 秒再触发 `lyrics.offset_later`
- **THEN** 偏移保持 +30 秒

#### Scenario: 全屏等效键

- **WHEN** 用户在全屏同步歌词视图按 `,` 或 `.`
- **THEN** 偏移分别按 `lyrics.offset_earlier` 与 `lyrics.offset_later` 调整
- **AND** 不打开设置面板

#### Scenario: 列表层等效键

- **WHEN** 用户在曲目列表按 `[` 或 `]`
- **THEN** 偏移分别按 `lyrics.offset_earlier` 与 `lyrics.offset_later` 调整
- **AND** 按 `,` 打开设置面板

#### Scenario: 使用配置步长

- **WHEN** `lyrics_offset_step` 为 `1000` 时用户在列表视图按 `]`
- **THEN** 当前曲目的歌词偏移增加 1 秒，状态栏提示 `Lyrics offset +1.0s`
