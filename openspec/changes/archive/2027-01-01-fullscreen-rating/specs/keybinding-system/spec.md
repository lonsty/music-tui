## MODIFIED Requirements

### Requirement: 曲目评分键位

键位注册表 SHALL 把 ActionID `library.rate` 绑定到物理键 `v`，作用于本地曲目列表与歌单曲目层（tracklist）、分组视图、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层、曲目信息浮层以及全屏播放器（无浮层时作用于正在播放曲目），描述与提示文案中英文均需存在；其他输入作用域 SHALL NOT 绑定该键。

#### Scenario: 按 v 解析为曲目评分

- **WHEN** 用户在本地曲目列表按 `v`
- **THEN** 解析为 `library.rate`
- **WHEN** 用户在最近播放浮层或曲目信息浮层按 `v`
- **THEN** 解析为 `library.rate`

#### Scenario: 全屏按 v 解析为曲目评分

- **WHEN** 用户在全屏播放器按 `v`
- **THEN** 解析为 `library.rate`
- **AND** 该绑定出现在 README 全屏键位表中

#### Scenario: 输入作用域不受影响

- **WHEN** 用户在搜索输入框输入 `v`
- **THEN** 字符进入输入框而不触发评分

### Requirement: 无兼容别名

旧键 `Q`、`z` 及旧语义 `r` 重命名、`n` 新建 SHALL NOT 绑定到任何 ActionID；按下 SHALL 静默无效果，且 SHALL NOT 出现在任何提示中。旧键 `v` 已重新定义为 `library.rate`（曲目评分），不属于兼容别名。SHALL NOT 提供兼容设置或迁移路径。

#### Scenario: 旧键无效果

- **WHEN** 用户在曲目列表按 `Q` 或 `z`
- **THEN** 浏览层级与队列面板均不变化
- **AND** 不显示任何错误或提示

#### Scenario: 无兼容设置项

- **WHEN** 查看设置面板与持久化配置
- **THEN** 不存在启用旧键或键位兼容的开关
- **AND** 不存在键位迁移逻辑

## ADDED Requirements

### Requirement: 全屏收藏键位

键位注册表 SHALL 在全屏播放器作用域（fullscreen）把 `library.like` 绑定到 `L`，与曲目列表、浮层保持同一物理键；触发时作用于正在播放曲目（全屏之上打开浮层时仍作用于浮层光标条目），切换其收藏状态并更新 `isFavorite`；无正在播放曲目时 SHALL 静默无操作。全屏视图下的 `L` SHALL NOT 触发歌单列表整单收藏。帮助浮层与 README 生成键位表 SHALL 在全屏分组列出该绑定。

#### Scenario: 全屏按 L 收藏正在播放曲目

- **WHEN** 用户在全屏播放器按 `L`
- **THEN** 解析为 `library.like` 并切换正在播放曲目的收藏状态
- **AND** 全屏控制条的心形图标随之更新

#### Scenario: 全屏无当前曲目静默

- **WHEN** 没有正在播放曲目时用户在全屏播放器按 `L`
- **THEN** 返回空命令且不显示错误
