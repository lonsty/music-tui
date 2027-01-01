## ADDED Requirements

### Requirement: CLI 记录播放历史

CLI SHALL 提供可重复的 `--record-play <路径>` 与 `--record-play-search <查询>`：
对仍在曲库中的对应曲目（查询按共享搜索语义匹配，去重保序）各记录一次完整
播放（更新最近播放历史、累计播放统计的计数与最近播放时间并追加播放日志），
使用与 TUI 播放相同的写入规则，并打印 `Recorded N plays for M tracks`；可选
修饰旗标 `--played-at <Unix 秒>` SHALL 指定播放时间（缺省为当前时间，非整数
或负数退出 2）；`--dry-run` MUST 只打印 `Would record N plays for M tracks`
且不写库；未知路径 MUST 以退出码 1 退出且不写入任何记录；路径/查询为空或与
其他一次性模式组合时 MUST 以退出码 2 退出；帮助输出 SHALL 列出这些选项。

#### Scenario: 记录一次播放
- **WHEN** 曲库含曲目 A，用户运行 `--record-play <A 路径>`
- **THEN** 打印 `Recorded 1 plays for 1 tracks`，`--history` 与 `--stats` 反映该次播放

#### Scenario: 预览模式不写入
- **WHEN** 用户运行 `--record-play <A 路径> --dry-run`
- **THEN** 打印 `Would record 1 plays for 1 tracks` 且播放历史与统计不变

#### Scenario: 按查询批量记录并指定时间
- **WHEN** 曲库含 A、B 两首匹配 `jazz`，用户运行 `--record-play-search jazz --played-at 1700000000`
- **THEN** 两首曲目各记录一次播放且最近播放时间为指定时刻

#### Scenario: 未知路径
- **WHEN** 用户运行 `--record-play /not/in/library.mp3`
- **THEN** 以退出码 1 退出且不写入任何记录
