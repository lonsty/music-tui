## ADDED Requirements

### Requirement: 收听排行条数命令行旗标

命令行 SHALL 支持修饰旗标 `--listening-stats-top <N>`：`N` 必须为正整数（夹紧到 1..50）且只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出并输出可读错误）。提供时 SHALL 以该值覆盖该次调用的收听排行条数上限（默认读取设置 `listening_stats_top_limit`，缺失或非法回退 5），同时作用于文本统计、JSON 统计与 `--listening-stats-export-artists/albums/genres` 导出；帮助输出 SHALL 列出该选项。

#### Scenario: 指定排行条数为 10

- **WHEN** 播放日志覆盖 12 位不同艺术家，用户运行 `music-tui --listening-stats --listening-stats-top 10`
- **THEN** 文本输出包含 10 行 `Top artist:` 且退出码为 0

#### Scenario: 单独使用被拒绝

- **WHEN** 用户单独传入 `--listening-stats-top 10`，或传入非正整数 `abc` 或 `0`
- **THEN** 以退出码 2 退出并输出可读错误
