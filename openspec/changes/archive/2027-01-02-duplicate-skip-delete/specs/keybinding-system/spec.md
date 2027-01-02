## ADDED Requirements

### Requirement: 重复曲目移除副本键位

键位注册表 SHALL 在重复曲目浮层作用域把 `duplicates.remove_duplicates` 绑定到 `X`；其他作用域 SHALL NOT 把 `X` 解析为该动作（本地曲库的 `X` 仍为 `library.prune_missing`）。帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 重复浮层 X 解析为移除副本

- **WHEN** 重复曲目浮层打开时按下 `X`
- **THEN** 按键解析为 `duplicates.remove_duplicates` 并进入或执行移除副本确认流程

#### Scenario: 帮助与 README 列出该键位

- **WHEN** 用户查看帮助浮层或 README 重复曲目键位表
- **THEN** 可见 `X` 对应移除重复副本（保留最佳版本）
