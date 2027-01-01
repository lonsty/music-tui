## ADDED Requirements

### Requirement: 曲目信息展示首播与最近播放

曲目信息浮层在已有播放统计行之后 SHALL 增加 `First played` 行与 `Recent plays` 行组：首播时间显示相对时间加括号内本地 `YYYY-MM-DD HH:MM`，最近播放按时间倒序最多 5 条，每条为本地 `YYYY-MM-DD HH:MM`。数据取自播放日志 `play_log`；无播放日志时 SHALL 省略这两个行组，统计加载失败时同样省略，且 SHALL NOT 改变既有字段顺序、滚动与关闭行为。

#### Scenario: 显示首播与最近播放

- **WHEN** 曲目在播放日志中有 3 条非零时间戳记录且用户打开其曲目信息浮层
- **THEN** 浮层显示 `First played` 行与最早记录的相对时间及绝对时间
- **AND** `Recent plays` 按时间倒序显示 3 条记录且首条为最近一次播放

#### Scenario: 最近播放最多五条

- **WHEN** 曲目在播放日志中有 7 条记录
- **THEN** `Recent plays` 只显示最近 5 条且顺序为时间倒序

#### Scenario: 无播放日志省略行组

- **WHEN** 曲目只有累计统计而没有播放日志记录
- **THEN** 浮层显示 `Plays` 与 `Last played` 行但不显示 `First played` 与 `Recent plays` 行
