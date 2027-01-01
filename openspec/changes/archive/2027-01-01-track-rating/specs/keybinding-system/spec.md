## ADDED Requirements

### Requirement: 曲目评分键位

键位注册表 SHALL 把 ActionID `library.rate` 绑定到物理键 `v`，作用于本地曲目列表与歌单曲目层（tracklist）、分组视图、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层以及曲目信息浮层，描述与提示文案中英文均需存在；全屏播放器与其他输入作用域 SHALL NOT 绑定该键。

#### Scenario: 按 v 解析为曲目评分

- **WHEN** 用户在本地曲目列表按 `v`
- **THEN** 解析为 `library.rate`
- **WHEN** 用户在最近播放浮层或曲目信息浮层按 `v`
- **THEN** 解析为 `library.rate`

#### Scenario: 输入作用域不受影响

- **WHEN** 用户在搜索输入框输入 `v`
- **THEN** 字符进入输入框而不触发评分
