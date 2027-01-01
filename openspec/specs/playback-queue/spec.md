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

队列 SHALL 在切歌、切换 Tab、打开浮层时保留；退出应用时 SHALL 把剩余队列项保存到本地存储，下次启动时恢复并跳过已不在曲库中的曲目（保持原顺序与去重）；启动恢复 SHALL NOT 自动播放队列项，也不改变上次会话曲目；手动从曲库选曲 SHALL NOT 清空队列。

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

队列浮层中触发 `queue.sort` SHALL 按与本地曲库相同的循环顺序（艺术家/专辑、标题、专辑、年份、时长、格式、最近添加）切换排序方式，并把队列中仍存在于曲库的条目按新顺序重排：缺失曲目的条目 SHALL 保持在队列中的原索引位置不变，其余条目依次填入剩余位置；队列条目不超过 1 项时触发 SHALL 无操作且不显示提示。排序前过滤生效时 SHALL 先清除过滤，光标 SHALL 复位到首行，状态栏 SHALL 显示本地化排序名称瞬态提示（2 秒自动清除）。排序后 5 秒内触发 `queue.undo_clear` SHALL 恢复排序前的完整队列顺序与光标；排序后队列被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。队列排序 SHALL NOT 影响当前播放、本地曲库排序方式或歌单。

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
