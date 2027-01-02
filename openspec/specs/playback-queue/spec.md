# playback-queue Specification

## Purpose
定义临时播放队列的入队、消费顺序、面板操作与生命周期，让用户在不破坏当前播放列表的情况下临时插入想听的曲目。

## Requirements

### Requirement: 入队操作

选中曲目时，触发 `queue.insert_next` SHALL 将其插入当前曲目之后；触发 `queue.append` SHALL 追加到队尾；已存在于队列中的曲目再次入队 SHALL 被忽略。

#### Scenario: 下一首播放

- **WHEN** 用户选中曲目并触发 `queue.insert_next`
- **THEN** 该曲目成为队列首项
- **AND** 下一次切歌时首先播放它

#### Scenario: 重复入队

- **WHEN** 曲目已在队列中且用户再次触发 `queue.insert_next` 或 `queue.append`
- **THEN** 队列保持不变并提示已在队列中

### Requirement: 队列消费顺序

自然播完或触发 `playback.next` 时，若队列非空，SHALL 先播放队首并从队列移除；队列为空时 SHALL 按当前播放模式继续。消费导致队列缩短后，队列浮层光标 SHALL 被夹紧到当前队列范围，不出现越界光标或无高亮行。

#### Scenario: 队列优先

- **WHEN** 当前曲目结束且队列非空
- **THEN** 播放队首曲目
- **AND** 该曲目从队列移除

#### Scenario: 队列耗尽

- **WHEN** 当前曲目结束且队列为空
- **THEN** 按当前播放模式选择下一首

#### Scenario: 消费后光标夹紧

- **WHEN** 队列浮层光标位于末项且队列消费移除队首曲目
- **THEN** 光标夹紧到缩短后的队列末项
- **AND** 浮层始终高亮一个有效队列项

### Requirement: 队列面板

触发 `queue.open` SHALL 打开队列面板，显示顺序与当前位置；每行 SHALL 在右侧显示曲目时长（缺失曲目或时长未知时不显示但保持对齐），宽度不足时丢弃时长列而不截断标题；标题行 SHALL 在宽度允许时显示队列总时长（仅统计仍在库中的曲目）。面板支持逐行移动、首尾跳转、按可见高度翻页、跳到正在播放（`nav.jump_playing`）、移除选中项、移动选中项、随机重排、播放选中项与清空；触发 `queue.close` SHALL 关闭面板。重新打开队列面板 SHALL 夹紧光标到当前队列范围并保持选中项可见，SHALL NOT 重置已选中的队列项。清空、移除、移动或随机重排后 SHALL 在 5 秒内允许通过 `queue.undo_clear` 恢复操作前的完整队列顺序与光标并显示本地化恢复提示；超过 5 秒、清空后队列已非空、移除、移动或重排后队列又被其他操作改变，或队列被消费/播放后 SHALL 不再恢复并提示撤销已过期；没有撤销记录时触发 `queue.undo_clear` SHALL 不改动队列并提示无可撤销操作。

#### Scenario: 移除队列项

- **WHEN** 队列面板打开且用户触发 `queue.remove`
- **THEN** 选中项从队列移除，光标保持有效

#### Scenario: 移除后撤销

- **WHEN** 队列面板打开且用户触发 `queue.remove` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 被移除项回到原位置，队列恢复为移除前的顺序与光标位置
- **AND** 状态栏显示恢复提示

#### Scenario: 移除后队列被改动不恢复

- **WHEN** 用户移除选中项后 5 秒内又对队列做了其他改动（入队、移动或再次移除），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 清空队列

- **WHEN** 用户触发 `queue.clear`
- **THEN** 队列清空，当前播放不受影响

#### Scenario: 清空后撤销

- **WHEN** 队列面板打开且队列含多首曲目，用户触发 `queue.clear` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为清空前的完整顺序与光标位置
- **AND** 状态栏显示恢复提示

#### Scenario: 撤销超时或队列已变化

- **WHEN** 清空队列超过 5 秒后触发 `queue.undo_clear`，或清空后队列已重新入队了曲目，或在清空后触发了播放选中/队首消费
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 无撤销记录

- **WHEN** 队列浮层打开且没有撤销记录时用户触发 `queue.undo_clear`
- **THEN** 队列保持不变并提示无可撤销操作

#### Scenario: 关闭面板

- **WHEN** 用户触发 `queue.close`
- **THEN** 面板关闭且队列内容保持不变

#### Scenario: 翻页

- **WHEN** 队列面板打开且用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 光标按浮层可见高度向下或向上移动
- **AND** 光标始终限制在队列有效范围内并保持可见

#### Scenario: 重新打开队列保留光标

- **WHEN** 用户在队列面板选中第 2 项后关闭面板，再次触发 `queue.open`
- **THEN** 光标仍位于第 2 项
- **AND** 选中项在浮层可见范围内

#### Scenario: 队列缩短后打开夹紧光标

- **WHEN** 队列长度小于光标保存位置时用户触发 `queue.open`
- **THEN** 光标被夹紧到队列最后一项
- **AND** 不出现越界选中或空行高亮

#### Scenario: 移动队列项

- **WHEN** 队列面板打开且用户触发 `queue.move_down` 或 `queue.move_up`
- **THEN** 选中项与相邻项交换顺序，光标跟随该曲目移动
- **AND** 首项触发 `queue.move_up` 或末项触发 `queue.move_down` 时队列顺序不变

#### Scenario: 移动后关闭面板保留新顺序

- **WHEN** 用户在队列面板移动选中项后关闭面板并再次打开
- **THEN** 队列按移动后的顺序显示
- **AND** 光标仍位于被移动的曲目

#### Scenario: 播放选中队列项

- **WHEN** 队列面板打开且用户触发 `queue.play_selected`
- **THEN** 播放光标选中的曲目
- **AND** 该曲目与其之前的队列项从队列移除
- **AND** 面板关闭且光标夹紧到剩余队列范围

#### Scenario: 播放已缺失的队列项

- **WHEN** 光标选中的队列项已不在曲库中且用户触发 `queue.play_selected`
- **THEN** 不开始播放且队列保持不变
- **AND** 状态栏显示该曲目缺失的提示

#### Scenario: 队列显示曲目与总时长

- **WHEN** 队列中包含带时长的曲目，用户打开队列面板
- **THEN** 每行右侧显示该曲目时长，缺失或时长未知的行不显示时长但列对齐
- **AND** 标题行在宽度允许时显示队列总时长（只计入仍在库中的曲目）

#### Scenario: 窄宽度丢弃时长列

- **WHEN** 终端宽度不足以同时容纳序号、标题与时长列
- **THEN** 时长列被丢弃，标题文本保持完整且不溢出

#### Scenario: 移动后撤销

- **WHEN** 队列面板打开且用户触发 `queue.move_down` 或 `queue.move_up` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为移动前的完整顺序且光标回到移动前的选中项
- **AND** 状态栏显示恢复提示

#### Scenario: 移动后队列被改动不恢复

- **WHEN** 用户移动选中项后 5 秒内又对队列做了其他改动（再次移动、入队、移除或清空），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 跳到正在播放

- **WHEN** 队列中含有正在播放的曲目且用户触发 `nav.jump_playing`
- **THEN** 光标移动到该曲目所在行并滚动到可见
- **AND** 浮层保持打开

#### Scenario: 播放曲目不在队列

- **WHEN** 当前无播放曲目或正在播放曲目不在队列（或过滤结果）中时触发 `nav.jump_playing`
- **THEN** 光标保持原位并显示本地化提示

### Requirement: 队列持久化与恢复

队列 SHALL 在切歌、切换 Tab、打开浮层时保留；每次队列内容或跳过标记变更（入队、移除、消费、移动、随机重排、排序、反转、去重、移除缺失、缺失置后、清空、跳过切换、清除跳过、撤销）SHALL 立即把当前队列与跳过标记写入本地存储（`queue_ids` 与 `queue_skipped`，空队列写入空值清除），退出应用时 SHALL 继续保存剩余队列项到本地存储，下次启动时恢复并跳过已不在曲库中的曲目（保持原顺序与去重）；启动恢复 SHALL NOT 自动播放队列项，也不改变上次会话曲目；手动从曲库选曲 SHALL NOT 清空队列。

#### Scenario: 跨曲目保留

- **WHEN** 队列非空时用户手动播放另一首曲目
- **THEN** 队列内容保持不变

#### Scenario: 退出后恢复队列

- **WHEN** 用户向队列加入若干曲目后退出并重新启动应用
- **THEN** 队列按退出时的顺序恢复这些曲目
- **AND** 当前播放曲目与播放状态按既有会话恢复规则处理，不因恢复队列而自动播放

#### Scenario: 恢复时跳过缺失曲目

- **WHEN** 队列中包含已从曲库删除的曲目，用户退出后重新启动应用
- **THEN** 恢复后的队列只包含仍存在于曲库的曲目
- **AND** 剩余曲目顺序保持不变

#### Scenario: 空队列退出

- **WHEN** 用户清空队列后退出并重新启动应用
- **THEN** 队列为空

#### Scenario: 运行时立即持久化

- **WHEN** 用户在未退出应用的情况下完成入队、移除、清空、跳过切换或撤销等队列变更
- **THEN** 存储中的 `queue_ids` 与 `queue_skipped` 立即反映变更后的队列与跳过标记
- **AND** 清空队列后 `queue_ids` 立即为空

### Requirement: 队列浮层搜索

播放队列浮层 SHALL 支持 `/`（`library.search`）打开搜索输入框，按与本地曲库一致的搜索语义（大小写不敏感子串，支持 `s:`/`a:`/`t:`/`f:`/`g:`/`y:` 字段前缀）实时过滤队列显示行；过滤 SHALL 只隐藏不匹配的行，SHALL NOT 修改队列内容与顺序。过滤态下导航与队列操作 SHALL 作用于显示光标对应的真实队列项；`Enter` 播放选中项并关闭浮层且保留过滤，`Esc` 先取消输入或清除过滤再关闭浮层。过滤生效且输入关闭时头部 SHALL 显示查询词与 `library.clear_filter` 提示，无匹配时显示无结果空态与清除提示；队列变化后过滤结果 SHALL 重算并夹紧光标，清空队列 SHALL 同时清除过滤。无色终端 SHALL 输出纯文本。

#### Scenario: 过滤队列浮层

- **WHEN** 用户在队列浮层按 `/` 并输入查询词（例如 `a:kind`）
- **THEN** 浮层只显示按统一搜索语义匹配查询词（例如专辑名包含 `kind`）的队列项
- **AND** 队列内容与顺序保持不变

#### Scenario: 过滤态导航与操作

- **WHEN** 队列过滤器显示多个结果时用户导航并触发 `queue.move_down`、`queue.remove` 或 `queue.play_selected`
- **THEN** 操作作用于显示光标对应的真实队列项
- **AND** 过滤结果按最新队列重新计算且光标被夹紧到有效范围

#### Scenario: 取消与清除过滤

- **WHEN** 用户在队列搜索输入态按 `Esc`，或输入关闭后再次按 `Esc`
- **THEN** 第一次取消输入并清除过滤，第二次关闭浮层
- **AND** 过滤清除后完整队列重新显示

#### Scenario: 过滤 chip 与无结果空态

- **WHEN** 用户关闭搜索输入但过滤仍生效，或查询无匹配项
- **THEN** 头部显示查询词与清除提示，或无匹配时显示包含查询词的空态与清除提示

#### Scenario: 前缀搜索队列项

- **WHEN** 用户在队列浮层搜索输入 `g:jazz` 或 `y:1959`
- **THEN** 浮层只显示流派或年份匹配这些前缀的队列项
- **AND** 已在队列中的缺失曲目不匹配非空查询

#### Scenario: 清空队列清除过滤

- **WHEN** 队列过滤生效时用户触发 `queue.clear`
- **THEN** 队列与过滤同时清空

#### Scenario: 播放后保留过滤

- **WHEN** 用户在过滤结果中按 `Enter` 播放选中队列项
- **THEN** 浮层关闭
- **AND** 再次打开队列浮层时过滤仍生效直到用户清除

### Requirement: 队列保存为歌单

队列浮层触发 `queue.save_playlist` SHALL 把当前队列的全部真实曲目（过滤生效时也保存完整队列而非过滤子集）按队列顺序保存为一个新歌单：歌单名称使用本地化的默认队列名称（如 `Queue` / `队列`），若已存在同名歌单 SHALL 依次追加 ` (2)`、` (3)` 等数字后缀直到不重名；仅保存仍存在于曲库的曲目并保持原顺序，缺失曲目跳过。保存成功后状态栏 SHALL 显示包含曲目数与歌单名的本地化瞬态提示（2 秒自动清除），保存失败时显示本地化错误提示；保存 SHALL NOT 修改队列内容、队列过滤、光标或关闭浮层。队列为空时触发 SHALL 不创建歌单并提示队列为空状态信息。

#### Scenario: 保存队列为歌单

- **WHEN** 队列包含曲目 A、B、C，用户在队列浮层触发 `queue.save_playlist`
- **THEN** 创建名为 `Queue` 的新歌单，顺序包含 A、B、C
- **AND** 状态栏显示包含 3 与歌单名的成功提示
- **AND** 队列与浮层保持不变

#### Scenario: 重名后缀

- **WHEN** 歌单列表已存在 `Queue`，用户再次触发 `queue.save_playlist`
- **THEN** 新歌单命名为 `Queue (2)`

#### Scenario: 过滤态保存完整队列

- **WHEN** 队列过滤生效且只显示部分行，用户触发 `queue.save_playlist`
- **THEN** 新歌单包含完整队列的全部曲目并保持原顺序

#### Scenario: 空队列

- **WHEN** 队列为空时用户在队列浮层触发 `queue.save_playlist`
- **THEN** 不创建歌单并提示队列为空

### Requirement: 队列随机重排

队列浮层中触发 `queue.shuffle` SHALL 将当前队列条目的顺序随机打乱（Fisher-Yates）：打乱后 SHALL 包含与打乱前完全相同的曲目集合，队列长度不变，缺失曲目条目保留在原队列中参与打乱；过滤生效时 SHALL 先清除过滤；队列不超过 1 项时触发 SHALL 无操作且不显示提示。打乱后光标 SHALL 复位到首行，状态栏 SHALL 显示包含队列长度的本地化瞬态提示（2 秒自动清除）。打乱 SHALL NOT 影响当前播放、播放模式或歌单。

#### Scenario: 随机重排队列

- **WHEN** 队列包含 5 首曲目且用户触发 `queue.shuffle`
- **THEN** 队列顺序改变且曲目集合与长度不变
- **AND** 状态栏显示重排提示且光标位于首行

#### Scenario: 过滤态重排清除过滤

- **WHEN** 队列浮层过滤生效时用户触发 `queue.shuffle`
- **THEN** 过滤被清除且完整队列按新顺序显示

#### Scenario: 空或单项队列无操作

- **WHEN** 队列为空或只有 1 首曲目时用户触发 `queue.shuffle`
- **THEN** 队列不变且不显示提示

### Requirement: 队列按字段排序

队列浮层中触发 `queue.sort` SHALL 按与本地曲库相同的循环顺序（艺术家/专辑、标题、专辑、年份、时长、格式、最近添加、曲风、播放次数）切换排序方式，并把队列中仍存在于曲库的条目按新顺序重排：缺失曲目的条目 SHALL 保持在队列中的原索引位置不变，其余条目依次填入剩余位置；队列条目不超过 1 项时触发 SHALL 无操作且不显示提示。排序前过滤生效时 SHALL 先清除过滤，光标 SHALL 复位到首行，状态栏 SHALL 显示本地化排序名称瞬态提示（2 秒自动清除）。排序后 5 秒内触发 `queue.undo_clear` SHALL 恢复排序前的完整队列顺序与光标；排序后队列被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。队列排序 SHALL NOT 影响当前播放、本地曲库排序方式或歌单。

#### Scenario: 按标题排序队列

- **WHEN** 队列包含多首曲目且用户在队列浮层触发 `queue.sort` 切换到标题排序
- **THEN** 仍在曲库中的队列条目按标题（大小写不敏感）重新排列，缺失条目保持原索引位置
- **AND** 状态栏显示本地化标题排序提示且光标位于首行

#### Scenario: 循环切换排序方式

- **WHEN** 用户连续触发 `queue.sort`
- **THEN** 排序方式按艺术家/专辑、标题、专辑、年份、时长、格式、最近添加的顺序循环切换
- **AND** 本地曲库的排序方式保持不变

#### Scenario: 过滤态排序清除过滤

- **WHEN** 队列浮层搜索过滤生效时用户触发 `queue.sort`
- **THEN** 搜索过滤被清除并显示完整队列的排序结果
- **AND** 光标位于首行

#### Scenario: 空或单项队列无操作

- **WHEN** 队列为空或只有 1 首曲目时用户触发 `queue.sort`
- **THEN** 队列不变且不显示提示

#### Scenario: 撤销队列排序

- **WHEN** 用户触发 `queue.sort` 后 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为排序前的完整顺序且光标回到排序前的选中项
- **AND** 状态栏显示恢复提示

#### Scenario: 排序后队列被改动不恢复

- **WHEN** 用户触发 `queue.sort` 后 5 秒内又对队列做了其他改动（入队、移除、移动或清空），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

### Requirement: 队列入队撤销

通过 `queue.append` 或 `queue.insert_next` 成功入队曲目（来源不限：曲目列表、最近播放浮层、最常播放浮层、收听统计浮层）或通过分组、歌单、重复曲目报告的整批入队新增了队列条目后，SHALL 在 5 秒内允许通过 `queue.undo_clear` 撤销该次入队：队列恢复为入队前的完整顺序与光标位置并显示本地化恢复提示。重复入队（未新增条目）SHALL NOT 改变已有的待撤销快照。入队后又发生其他入队、移除、移动、重排、清空或播放消费，或超过 5 秒时，撤销 SHALL 提示已过期且队列不变。

#### Scenario: 撤销队尾入队

- **WHEN** 队列含 A、B，用户触发 `queue.append` 加入 C 后在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为 A、B 且光标回到入队前位置
- **AND** 状态栏显示恢复提示

#### Scenario: 撤销下一首播放

- **WHEN** 队列含 A、B，用户触发 `queue.insert_next` 加入 C 后触发 `queue.undo_clear`
- **THEN** 队列恢复为 A、B 且 C 不再排在首位

#### Scenario: 重复入队不改快照

- **WHEN** 队列含 A 且用户对已在队列中的 A 再次触发 `queue.append`
- **THEN** 队列不变且待撤销快照保持原样

#### Scenario: 入队后队列改动则过期

- **WHEN** 入队成功后用户又对队列做了其他改动（如再入队或移除），随后触发 `queue.undo_clear`
- **THEN** 队列保持当前状态不变并提示撤销已过期

#### Scenario: 撤销整批入队

- **WHEN** 队列含 A，用户在分组视图触发 `library.queue_group_append` 新增两首曲目后在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为仅含 A 且光标回到入队前位置
- **AND** 整批曲目全部已在队列中未新增条目时不改变已有待撤销快照

### Requirement: 队列去重

队列浮层中触发 `queue.dedupe` SHALL 移除队列中重复的曲目 ID，保留每个 ID 的首次出现与顺序（缺失曲目 ID 同样按首次保留）；触发时 SHALL 先清除过滤、光标复位到首行、状态栏显示包含移除数量的本地化瞬态提示（2 秒自动清除）。队列为空、只有 1 项或没有重复时触发 SHALL 无操作且不显示提示。去重后 5 秒内触发 `queue.undo_clear` SHALL 恢复去重前的完整队列顺序与光标；队列随后被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。去重 SHALL NOT 影响当前播放、播放模式或歌单。

#### Scenario: 去除重复条目

- **WHEN** 队列为 t1、t2、t1、t3、t2 且用户触发 `queue.dedupe`
- **THEN** 队列变为 t1、t2、t3，光标位于首行，状态栏显示 `Removed 2 duplicate tracks from the queue`（中文界面为本地化文案）

#### Scenario: 无重复与单项

- **WHEN** 队列没有重复项或只有 1 项时触发 `queue.dedupe`
- **THEN** 队列不变且状态栏不显示提示

#### Scenario: 撤销去重

- **WHEN** 用户触发 `queue.dedupe` 后 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为去重前的完整顺序与光标

#### Scenario: 过滤状态

- **WHEN** 队列浮层过滤生效时用户触发 `queue.dedupe`
- **THEN** 过滤被清除，队列按去重结果显示

### Requirement: 队列反转

队列浮层作用域（overlay.queue）的 `queue.reverse`（`V`）SHALL 把持久化队列的全部条目顺序原地反转（仍不在曲库的缺失条目一并反转并保持其相对位置），清空队列筛选、光标回到首项并显示本地化状态提示（含反转后的条目数）；反转结果 SHALL 持久化，重启后保持。队列条目不超过 1 项时 SHALL 为静默 no-op（不修改队列、不覆盖既有撤销快照、不显示提示）。反转 SHALL 纳入 5 秒撤销窗口，`queue.undo_clear`（`u`）恢复反转前的顺序与光标；过期或队列在反转后又被修改时撤销 SHALL 提示已过期且不改变队列。

#### Scenario: 反转队列

- **WHEN** 队列为 [t1, t2, t3]，用户在队列浮层按 `V`
- **THEN** 队列变为 [t3, t2, t1]，光标位于首项，状态提示 `Reversed 3 queued tracks`（中文 `已反转 3 首队列曲目`）

#### Scenario: 撤销反转

- **WHEN** 反转后 5 秒内用户按 `u`
- **THEN** 队列恢复为 [t1, t2, t3] 且光标回到反转前位置；超过 5 秒或队列已被修改时提示过期且不改队列

#### Scenario: 单项队列

- **WHEN** 队列为空或只有 1 项时用户按 `V`
- **THEN** 队列、撤销快照与状态消息均不变

### Requirement: 队列移除缺失条目

队列浮层作用域（overlay.queue）的 `queue.prune`（`X`）SHALL 移除持久化队列中所有已不在曲库的条目，保留仍在曲库条目的相对顺序；清空队列筛选并把光标夹紧到有效范围，显示含移除数量的本地化状态提示；结果 SHALL 持久化并在重启后保持。队列中没有缺失条目时 SHALL 为静默 no-op（不修改队列、不覆盖既有撤销快照、不显示提示）。移除 SHALL 纳入 5 秒撤销窗口，`queue.undo_clear`（`u`）恢复完整队列与光标；过期或队列在移除后又被修改时撤销 SHALL 提示已过期且不改变队列。

#### Scenario: 移除缺失条目

- **WHEN** 队列为 [t1, ghost, t2, ghost2]，用户在队列浮层按 `X`
- **THEN** 队列变为 [t1, t2]，光标位于有效范围内，状态提示 `Removed 2 missing tracks from the queue`（中文 `已移除 2 条缺失队列曲目`）

#### Scenario: 撤销移除

- **WHEN** 移除后 5 秒内用户按 `u`
- **THEN** 队列恢复为 [t1, ghost, t2, ghost2] 且光标回到移除前位置

#### Scenario: 无缺失条目

- **WHEN** 队列中所有 ID 都在曲库，用户按 `X`
- **THEN** 队列、撤销快照与状态消息均不变

### Requirement: 队列浮层过滤态导出

队列浮层触发 `queue.export_m3u`（`w`）时，若搜索过滤生效 SHALL 只把当前过滤出的队列条目按队列顺序写出（跳过曲库缺失项），无过滤时导出完整队列（跳过曲库缺失项）；输出文件仍为 `<数据目录>/exports/<队列默认歌单名>.m3u`，状态栏显示导出路径。

#### Scenario: 过滤态导出只含可见条目

- **WHEN** 队列含 A、B、C 三首曲目的同时在队列浮层过滤出仅含 B 的条目并按 `w`
- **THEN** 导出的 M3U 只包含 B

### Requirement: 批量入队撤销

通过 `queue.append_visible` 追加多个曲目 SHALL 只拍一次快照并作为队列撤销快照（5 秒窗口）；快照与队列当前状态一致时按 `u`（`queue.undo_clear`）SHALL 一次性恢复入队前的完整队列顺序与游标。后续队列变更（出队、清空等）SHALL 使该快照失效（沿用既有撤销规则）。

#### Scenario: 撤销整批入队

- **WHEN** 队列为空时通过 `queue.append_visible` 追加 3 首，5 秒内打开队列浮层按 `u`
- **THEN** 队列恢复为空

### Requirement: 队列浮层过滤后另存为歌单

队列浮层中 `queue.save_playlist`（`s`）SHALL 在搜索过滤生效时只把当前显示（过滤后）的队列条目按显示顺序保存为新歌单；未过滤时保存完整队列（缺失曲目由曲库跳过）。可见条目为 0（队列为空或过滤无匹配）时 SHALL 提示 `queue_empty` 且不创建歌单；保存后状态栏 SHALL 显示 `Saved %d tracks to %s`。

#### Scenario: 过滤后只保存可见条目

- **WHEN** 队列为 a、b、c，用户在队列浮层搜索过滤后可见 a 与 c 并按 `s`
- **THEN** 新歌单按顺序只包含 a 与 c，状态提示保存 2 条

#### Scenario: 未过滤保存完整队列

- **WHEN** 队列为 a、ghost、b 且未过滤，用户按 `s`
- **THEN** 新歌单包含 a 与 b（ghost 跳过），状态提示保存 2 条

#### Scenario: 过滤无匹配

- **WHEN** 队列浮层过滤结果为空且用户按 `s`
- **THEN** 提示 `queue_empty` 且不创建新歌单

### Requirement: 队列按播放次数排序

队列浮层排序字段为播放次数时，仍在曲库中的条目 SHALL 按累计播放次数从多到少排列，从未播放的条目排在最后，次数相同回退默认艺术家/专辑顺序；`queue.sort_desc` 倒序时已播放条目按次数从少到多排列、从未播放条目仍排在最后；缺失曲目条目仍保持原索引位置。切换到播放次数排序时 SHALL 异步加载累计播放次数；删除单曲统计或清除统计后缓存的计数 SHALL 失效并重新加载。

#### Scenario: 队列播放次数排序

- **WHEN** 队列包含播放 4 次的 A、播放 1 次的 B 与从未播放的 C，用户在队列浮层切换到播放次数排序
- **THEN** 队列重排为 A、B、C，5 秒内可撤销

#### Scenario: 队列播放次数倒序

- **WHEN** 队列处于播放次数排序且用户触发 `queue.sort_desc`
- **THEN** 已播放条目按次数从少到多排列，从未播放的 C 仍在最后

### Requirement: 队列条目跳过标记

持久化队列条目支持「跳过」标记（跳过状态与 `queue_ids` 一同持久化，重启恢复）：在队列浮层按 `h` 把选中条目标记为跳过，
按 `H` 取消跳过标记；跳过条目仍显示在队列浮层与 `--queue` 输出中（界面以暗色与
`⊘` 标记），但自动切下一首与随机抽取不会选中它；若全部条目均被跳过则回退
到完整队列；清空队列或重新入队清除跳过标记。系统 MUST 按上述规则执行。

#### Scenario: 切换跳过标记
- **WHEN** 用户在队列浮层对未跳过条目按 `h`
- **THEN** 条目被标记为跳过并持久化，界面显示跳过标记，状态栏提示

#### Scenario: 自动切歌跳过被跳过条目
- **WHEN** 队列下一首条目被标记为跳过
- **THEN** 自动前进跳过该条目并播放下一个未跳过条目

#### Scenario: 全部跳过时回退
- **WHEN** 队列全部条目均被标记为跳过
- **THEN** 自动前进使用完整队列顺序，不中断播放

#### Scenario: 恢复跳过条目
- **WHEN** 用户对已跳过条目按 `H`
- **THEN** 跳过标记被清除并持久化

### Requirement: 队列 JSON 跳过字段

`--queue-json` 的每个条目输出布尔 `skipped` 字段，默认 `false`；被标记跳过
的条目为 `true`。系统 MUST 按上述规则执行。

#### Scenario: JSON 输出跳过状态
- **WHEN** 运行 `--queue-json` 且某条目已标记跳过
- **THEN** 该条目对象包含 `"skipped": true`，其余条目为 `"skipped": false`

### Requirement: 队列试听不消费与移除已播进度

队列浮层中按 `l`（`queue.play_keep`）播放选中条目并关闭浮层，但不从队列移除
任何条目（队列顺序、跳过标记与撤销快照保持不变；选中缺失曲目给出现有缺失
提示）；按 `r`（`queue.drop_played`）移除队列中从头部到正在播放条目（含）的
全部条目并记录可 `u` 撤销的快照，状态栏提示移除数量；无正在播放曲目或正在
播放曲目不在队列中时不做改动并提示。系统 MUST 按上述规则执行。

#### Scenario: 按 l 试听保留队列
- **WHEN** 队列浮层光标选中第三条按 `l`
- **THEN** 开始播放该条且关闭浮层，队列条目与顺序保持不变

#### Scenario: 按 r 移除已播进度
- **WHEN** 正在播放的曲目位于队列第三个位置时按 `r`
- **THEN** 前三个条目被移除并提示，5 秒内按 `u` 可恢复

#### Scenario: 正在播放曲目不在队列
- **WHEN** 当前曲目不在队列时按 `r`
- **THEN** 队列保持不变并显示提示

### Requirement: 清除全部队列跳过标记

队列浮层中按 `U`（`queue.clear_skipped`）SHALL 清除队列中全部跳过标记并
持久化（`queue_skipped` 清空），状态栏提示清除数量；没有任何跳过标记时 MUST
不做改动并提示 `没有需要清除的跳过标记`；该操作 SHALL 记录可 `u` 撤销的
快照（5 秒内恢复原有跳过标记）。

#### Scenario: 清除全部跳过标记
- **WHEN** 队列中有 2 个被标记跳过的条目时按 `U`
- **THEN** 所有跳过标记被清除并提示已清除 2 条，5 秒内按 `u` 可恢复

#### Scenario: 无跳过标记时按 U
- **WHEN** 队列中没有任何跳过标记时按 `U`
- **THEN** 队列与撤销快照保持不变并显示提示

### Requirement: README 队列试听与清除已播说明

README SHALL 在生成的快捷键表之后补充说明：队列浮层中 `l` 试听选中条目
且不移除任何队列条目，`r` 移除从头部到正在播放曲目（含）的条目并可在
5 秒内用 `u` 撤销。

#### Scenario: 说明存在
- **WHEN** 用户阅读 README 快捷键区域后的说明段落
- **THEN** 可看到 `l` 与 `r` 在队列浮层中的行为说明

### Requirement: 队列文本列表标记跳过条目

`--queue-tracks` 文本输出 SHALL 在被标记跳过的队列条目行尾追加制表符与
`⊘`（`artist<TAB>title<TAB>path<TAB>⊘`），未跳过条目与 `<N> tracks` 结尾行
MUST 保持原有格式不变。

#### Scenario: 标记跳过条目
- **WHEN** 队列 `[A, B]` 中 B 被 `--queue-skip` 标记跳过并运行 `--queue-tracks`
- **THEN** B 所在行以 `\t⊘` 结尾，A 所在行保持三列格式

### Requirement: CLI 排除队列跳过条目

CLI SHALL 提供 `--exclude-skipped` 修饰旗标：与 `--export-queue`、
`--save-queue-playlist`、`--queue-tracks`、`--queue-json` 任一模式同用时，
在输出或保存歌单前排除仍被 `queue_skipped` 标记跳过的条目，其余条目顺序与
缺失条目处理 MUST 保持不变；未配合上述模式时 MUST 以退出码 2 退出。

#### Scenario: 导出排除跳过条目
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过并运行 `--export-queue out.m3u --exclude-skipped`
- **THEN** 导出的 M3U 仅包含 A

### Requirement: CLI 清除队列跳过标记

`--clear-queue-skipped` SHALL 清除持久化队列的全部跳过标记，把
`queue_skipped` 写为空并打印 `Cleared N skip markers`（N 为仍指向队列内条目的
标记数）；配合 `--dry-run` MUST 只打印 `Would clear N skip markers` 而不修改
数据；与其他模式组合时 MUST 退出 2。`--clear-queue` 清空队列时 SHALL 同时清空
`queue_skipped`，不遗留过期标记。系统 MUST 按上述规则执行。

#### Scenario: 清除全部跳过标记
- **WHEN** 队列有 3 条其中 2 条标记跳过时运行 `--clear-queue-skipped`
- **THEN** 打印 `Cleared 2 skip markers` 且 `queue_skipped` 为空，`queue_ids` 不变

#### Scenario: 清空队列同时清除跳过标记
- **WHEN** 队列存在跳过标记时运行 `--clear-queue`
- **THEN** `queue_ids` 变为 `[]` 且 `queue_skipped` 被清空

### Requirement: 队列浮层标题显示跳过数量

队列浮层标题 SHALL 在当前显示的条目中存在 N 个（N > 0）被标记跳过的条目时
追加 `⊘ N` 徽章（宽度不足时不显示）；没有跳过条目时不显示该徽章。系统 MUST
按上述规则执行。

#### Scenario: 显示跳过数量
- **WHEN** 队列 3 条中有 2 条标记跳过且无过滤
- **THEN** 标题显示 `⊘ 2`

#### Scenario: 过滤后只计可见条目
- **WHEN** 队列过滤后只剩一条未跳过条目
- **THEN** 标题不显示跳过徽章

### Requirement: 队列隐藏跳过条目与反转清除跳过

队列浮层 SHALL 提供动作 `queue.toggle_hide_skipped`（`M`）在显示全部条目与
隐藏被标记跳过的条目之间切换：隐藏态只显示未跳过条目（可与搜索过滤叠加），
状态栏提示 `Hiding skipped (N hidden)` / `Showing skipped`；没有跳过条目时
保持原样并提示 `No skipped entries to hide`。队列翻转 `queue.reverse`（`V`）
SHALL 清除全部跳过标记并持久化，`u` 撤销反转时 MUST 恢复原有顺序与跳过标记。
系统 MUST 按上述规则执行。

#### Scenario: 隐藏跳过条目
- **WHEN** 队列 3 条中 1 条标记跳过时按 `M`
- **THEN** 浮层只显示 2 条未跳过条目并提示隐藏数量，再按 `M` 恢复全部

#### Scenario: 反转清除并撤销恢复跳过标记
- **WHEN** 队列 [a, b, c] 中 b 标记跳过时按 `V` 后 5 秒内按 `u`
- **THEN** 反转后跳过标记清空，撤销后顺序与 b 的跳过标记恢复

### Requirement: 队列缺失条目移至末尾

队列浮层 SHALL 提供动作 `queue.missing_last`（`m`）把队列中已不在曲库的缺失条目稳定移至队列末尾：保留现有条目与缺失条目各自的相对顺序，写回持久化队列 `queue_ids`，游标尽量停留在操作前选中的条目上并刷新当前搜索 / 隐藏跳过过滤视图；操作 SHALL 纳入 5 秒 `queue.undo_clear` 撤销快照，按 `u` 恢复操作前的顺序，下次其他队列变更后旧快照失效；缺失条目的跳过标记随其 ID 保留。队列为空、只有一条或缺失条目已位于末尾（顺序不变）时 SHALL 不改动队列并显示本地化无操作提示。

#### Scenario: 缺失条目移到末尾并撤销

- **WHEN** 队列为 `[a, ghost, b]`（`ghost` 不在曲库）时在队列浮层按 `m`
- **THEN** 队列变为 `[a, b, ghost]` 并持久化，状态栏提示移位数（1），5 秒内按 `u` 恢复为 `[a, ghost, b]`

#### Scenario: 已有序或无缺失时无操作

- **WHEN** 队列为 `[a, b]` 且无缺失条目，或队列为 `[a, ghost]` 缺失条目已在末尾时按 `m`
- **THEN** 队列顺序、持久化值与撤销快照均不改变，状态栏显示无操作提示

#### Scenario: 过滤视图下移动后保持选中

- **WHEN** 队列为 `[a, ghost, b]` 且搜索过滤只显示 `b` 时按 `m`
- **THEN** 队列变为 `[a, b, ghost]`，过滤视图仍显示 `b` 且游标停留在 `b`

### Requirement: 队列隐藏跳过筛选持久化

队列浮层的隐藏跳过视图（`queue.toggle_hide_skipped`）SHALL 持久化到设置键 `queue_hide_skipped`（`1` 开 / `0` 关，缺失或非法值回退关）：开启、关闭、`Esc` 清除过滤或队列操作级联清除隐藏标记时同步写回；重启后恢复为开启状态并在打开队列浮层时重建过滤视图，关闭浮层再次打开时保持。

#### Scenario: 隐藏跳过重启恢复

- **WHEN** 队列含被标记跳过的条目，用户在队列浮层按 `M` 隐藏跳过后退出并重新启动
- **THEN** 启动后 `queue_hide_skipped` 为 `1`，打开队列浮层时跳过条目仍被隐藏

#### Scenario: 清除后写回关

- **WHEN** 隐藏跳过生效时用户按 `M` 关闭或按 `Esc` 清除过滤
- **THEN** `queue_hide_skipped` 写回 `0`，完整队列重新显示

### Requirement: 队列隐藏跳过视图头部芯片与空态

队列浮层的隐藏跳过视图（`queue_hide_skipped` / `qHideSkipped`）生效时，非搜索态标题行 SHALL 在宽度允许时追加本地化隐藏计数芯片（英文 `⊘ N hidden`、中文 `⊘ 已隐藏 N`，N 为仍在队列中的跳过条目数）并附带 `queue.toggle_hide_skipped` 键位提示；宽度不足时 SHALL 省略该芯片而不换行或截断标题；无色终端（Ascii）SHALL 输出纯文本。隐藏跳过生效且搜索查询为空、可见条目为 0 时 SHALL 显示本地化全隐藏空态 `queue_hide_skipped_empty` 与清除筛选提示及清除芯片，而不是带空查询词的无结果文案；搜索查询同时生效且无匹配时 SHALL 保持原无结果空态；队列本身为空时 SHALL 仍显示 `queue_empty`。

#### Scenario: 隐藏视图显示计数芯片

- **WHEN** 队列 3 条中 1 条标记跳过，用户在队列浮层按 `M` 开启隐藏跳过
- **THEN** 标题行显示 `⊘ 1 hidden` 芯片与 `M` 键位提示，不显示可见跳过数徽章

#### Scenario: 全部隐藏时显示专用空态

- **WHEN** 队列所有条目均被标记跳过且用户开启隐藏跳过（无搜索查询）
- **THEN** 浮层显示 `queue_hide_skipped_empty` 文案与清除提示及清除芯片，不显示 `No results for ""`

#### Scenario: 搜索无匹配保持搜索空态

- **WHEN** 隐藏跳过生效时用户输入不匹配任何未跳过条目的查询
- **THEN** 浮层显示包含查询词的无结果空态与清除提示

#### Scenario: Ascii 终端纯文本

- **WHEN** 在 Ascii 颜色配置下渲染隐藏跳过视图标题与全隐藏空态
- **THEN** 输出不包含任何 SGR 转义序列

### Requirement: 队列移除跳过条目

队列浮层 SHALL 提供动作 `queue.remove_skipped`（`Y`）把队列中当前被标记跳过的条目全部移除：写回持久化队列 `queue_ids` 并清空 `queue_skipped`，刷新当前搜索 / 隐藏跳过过滤视图，游标尽量停留在操作前选中的条目上；操作 SHALL 纳入 5 秒 `queue.undo_clear` 撤销快照，按 `u` 恢复移除前的队列顺序与跳过标记，下次其他队列变更后旧快照失效；没有跳过条目时 SHALL 不改动队列、撤销快照与持久化值并显示本地化无操作提示。

#### Scenario: 移除跳过条目并撤销

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过时在队列浮层按 `Y`
- **THEN** 队列变为 `[a, c]` 并持久化，`queue_skipped` 清空，状态栏提示移除 1 条，5 秒内按 `u` 恢复为 `[a, b, c]` 且 `b` 重新标记跳过

#### Scenario: 无跳过条目时无操作

- **WHEN** 队列中没有任何跳过条目时按 `Y`
- **THEN** 队列顺序、持久化值与撤销快照均不改变，状态栏显示无操作提示

#### Scenario: 隐藏视图下移除后显示剩余条目

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过、隐藏跳过视图开启时按 `Y`
- **THEN** 队列变为 `[a, c]`，过滤视图显示 `a` 与 `c` 且标题不再显示隐藏计数芯片

### Requirement: CLI 移除跳过队列条目

CLI SHALL 提供 `--queue-remove-skipped` 模式：从持久化队列移除仍被 `queue_skipped` 标记的条目并把 `queue_skipped` 写为空字符串，打印 `Removed N skipped tracks from the queue`；配合 `--dry-run` MUST 只打印 `Would remove N skipped tracks from the queue` 且不写库；与其他一次性模式组合时 MUST 以退出码 2 退出。

#### Scenario: 移除持久化队列的跳过条目

- **WHEN** 队列为 `[a, b, c]` 且 `b` 标记跳过时运行 `--queue-remove-skipped`
- **THEN** 打印 `Removed 1 skipped tracks from the queue`，`queue_ids` 变为 `["a","c"]` 且 `queue_skipped` 为空

#### Scenario: 预览模式

- **WHEN** 队列存在跳过条目时运行 `--queue-remove-skipped --dry-run`
- **THEN** 打印 `Would remove N skipped tracks from the queue` 且 `queue_ids` 与 `queue_skipped` 不变

### Requirement: 队列浮层标题排序芯片

队列浮层非搜索态标题 SHALL 在队列排序字段不是默认艺术家/专辑排序或倒序生效时（宽度允许下）显示排序芯片：本地化排序字段名（如 `Title` / `标题`、`Plays` / `播放次数`），倒序时追加 `↓` 后缀；默认排序且正序时 SHALL NOT 显示该芯片；宽度不足时整块省略而不换行或截断标题；无色终端（Ascii）SHALL 输出纯文本；搜索输入态标题 SHALL 保持搜索输入布局不显示该芯片。

#### Scenario: 排序与倒序芯片

- **WHEN** 队列浮层按 `o` 切换到标题排序后按 `O` 开启倒序
- **THEN** 标题行显示 `Title ↓` 芯片（中文界面显示 `标题 ↓`）

#### Scenario: 默认排序不显示芯片

- **WHEN** 队列浮层使用默认艺术家/专辑正序排序
- **THEN** 标题行不显示排序芯片

#### Scenario: 搜索态隐藏芯片

- **WHEN** 队列浮层搜索输入打开
- **THEN** 标题行显示搜索输入框而不显示排序芯片

### Requirement: 队列浮层仅收藏筛选

队列浮层 SHALL 支持 `F`（`library.only_favorites`）仅收藏筛选：开启后只显示收藏集合中的队列条目，可与 `/` 搜索与 `M` 隐藏跳过叠加；筛选只影响显示，不修改队列内容与顺序，导航、播放、移除、移动、导出（`w`）与另存为歌单（`s`）作用于过滤后的可见条目；标题显示本地化仅收藏芯片，状态栏显示 `Favorites only: on/off`。筛选 SHALL 持久化到设置键 `queue_favorites_only`（`1` 开 / `0` 关，缺失或非法值回退关）：按 `F` 切换、`Esc` 清除仅收藏、队列操作级联清除过滤或清空队列时同步写回；关闭浮层保持状态，重启后恢复并在打开浮层时重建过滤。收藏集合加载或成员变更后 SHALL 重算筛选并夹紧光标；无搜索查询且无命中时显示本地化仅收藏空态，与搜索叠加无匹配时保持搜索无结果空态。

#### Scenario: 队列浮层仅收藏筛选
- **WHEN** 队列含已收藏与未收藏曲目时用户按 `F`
- **THEN** 只显示已收藏的队列条目，标题出现仅收藏芯片，状态栏提示开启，设置 `queue_favorites_only` 为 `1`，再次按 `F` 恢复完整队列并写回 `0`

#### Scenario: 与隐藏跳过叠加并清除
- **WHEN** 仅收藏筛选开启时用户按 `M` 隐藏跳过条目，随后按 `Esc`
- **THEN** 两个筛选同时清除并恢复完整队列，浮层保持打开，`queue_favorites_only` 与 `queue_hide_skipped` 写回 `0`

#### Scenario: 关闭浮层清除筛选
- **WHEN** 仅收藏筛选开启时用户关闭队列浮层并再次打开
- **THEN** 浮层仍只显示收藏的队列条目并显示仅收藏芯片，`queue_favorites_only` 保持 `1`

#### Scenario: 重启恢复
- **WHEN** 仅收藏筛选开启后用户退出并重新启动
- **THEN** 启动后 `queue_favorites_only` 为 `1`，打开队列浮层时仍只显示收藏的队列条目

#### Scenario: 队列操作级联清除写回
- **WHEN** 仅收藏筛选开启时用户执行反转或清空队列
- **THEN** 过滤被清除且 `queue_favorites_only` 写回 `0`

#### Scenario: 仅收藏无命中空态
- **WHEN** 收藏集合为空时用户开启仅收藏筛选且无搜索查询
- **THEN** 浮层显示仅收藏空态文案与清除提示，不显示空查询无结果文案
