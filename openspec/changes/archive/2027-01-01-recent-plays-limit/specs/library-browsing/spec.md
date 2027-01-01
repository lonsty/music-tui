## ADDED Requirements

### Requirement: 曲目信息最近播放条数可配置

曲目信息浮层（`i`）、`--track-info` 与 `--track-info-json` 加载最近播放记录
的数量 SHALL 由设置键 `recent_plays_limit` 决定（默认 5，范围 1–20；缺失、
非数字或越界值按 5 / 上下限处理）。该设置 MUST 不改变既有字段顺序与展示
格式。

#### Scenario: 默认显示 5 条
- **WHEN** 未设置 `recent_plays_limit` 且曲目播放 8 次
- **THEN** 最近播放在浮层与 CLI 中均只显示最近 5 条

#### Scenario: 配置更多条数
- **WHEN** 用户通过 `--set-setting recent_plays_limit=10` 设置后查看曲目信息
- **THEN** 最近播放显示最多 10 条记录
