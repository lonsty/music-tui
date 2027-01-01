## ADDED Requirements

### Requirement: CLI 最近播放排序字段

CLI 的 `--sort-by <字段>` SHALL 接受 `last_played`：已播放曲目按最近一次
播放时间从新到旧排列，从未播放的曲目排在最后，`--sort-desc` 时已播放曲目
反转为最久未播在前且从未播放的曲目仍在最后；字段候选补全 SHALL 包含
`last_played`。

#### Scenario: CLI 按最近播放排序
- **WHEN** 用户运行 `--list-tracks --sort-by last_played`
- **THEN** 输出按最近播放时间从新到旧排列且未播放曲目在最后
