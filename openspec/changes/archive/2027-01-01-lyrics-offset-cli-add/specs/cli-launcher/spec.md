## ADDED Requirements

### Requirement: CLI 相对调整歌词偏移

CLI SHALL 提供 `--lyrics-offset-add <毫秒>` 修饰旗标，与 `--lyrics-offset`、
`--lyrics-offset-search`、`--lyrics-offset-playlist` 之一同用时把目标偏移设为
该曲目当前已保存偏移（无则为 0）加上该增量并截断到 ±30000 毫秒，而不是设为
`--offset-ms`；与 `--offset-ms` 同用或缺少偏移设置模式时 MUST 以退出码 2 退出；
`--dry-run` SHALL 只打印 `Would set lyrics offset ...` 预览。

#### Scenario: 相对调整偏移
- **WHEN** 曲目已保存偏移 500 ms，用户运行 `--lyrics-offset <路径> --lyrics-offset-add 500`
- **THEN** 偏移变为 1000 ms 并打印 `Set lyrics offset for <标题> to +1.0s`

#### Scenario: 越界截断
- **WHEN** 当前偏移为 30000 ms 时运行 `--lyrics-offset <路径> --lyrics-offset-add 1000`
- **THEN** 偏移保持 30000 ms
