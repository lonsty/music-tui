## ADDED Requirements

### Requirement: README 队列试听与清除已播说明

README SHALL 在生成的快捷键表之后补充说明：队列浮层中 `l` 试听选中条目
且不移除任何队列条目，`r` 移除从头部到正在播放曲目（含）的条目并可在
5 秒内用 `u` 撤销。

#### Scenario: 说明存在
- **WHEN** 用户阅读 README 快捷键区域后的说明段落
- **THEN** 可看到 `l` 与 `r` 在队列浮层中的行为说明
