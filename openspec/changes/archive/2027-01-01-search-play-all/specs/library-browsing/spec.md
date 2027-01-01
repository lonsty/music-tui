## ADDED Requirements

### Requirement: 搜索输入从首个匹配项播放

曲库搜索输入框内按 `Ctrl+J`（`library.search_play_all`，终端中 `Ctrl+Enter` 通常也发送 `Ctrl+J`）SHALL 关闭搜索
输入并保留查询作为过滤条件，把光标移到首个可见匹配结果并开始播放该曲目，
效果等同于清空光标定位后按 `Enter`；没有匹配结果时 MUST 仅关闭搜索输入且
不报错。其他作用域的搜索框按 `Ctrl+J` SHALL 按普通 `Enter` 的播放选中
结果语义处理。

#### Scenario: 从首个匹配项播放
- **WHEN** 搜索框输入 `miles` 且光标停在第三条匹配项时按 `Ctrl+J`
- **THEN** 搜索输入关闭、过滤保留，并播放第一条匹配曲目
