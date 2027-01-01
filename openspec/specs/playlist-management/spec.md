# playlist-management Specification

## Purpose
定义歌单的整理能力：顺序调整、移除撤销、创建入口与计数一致性，使歌单从“能存歌”变成“能维护”。所有整理操作即时持久化，避免重进页面后状态丢失。

## Requirements

### Requirement: 歌单内顺序调整

歌单曲目层级中，触发 `playlist.move_down` / `playlist.move_up` SHALL 将选中曲目下移 / 上移一位并立即持久化；首项上移与末项下移 SHALL 无效果。

#### Scenario: 上移

- **WHEN** 用户在歌单曲目列表触发 `playlist.move_up`
- **THEN** 选中曲目与其前一项交换位置
- **AND** 重启应用后顺序保持

#### Scenario: 边界

- **WHEN** 选中首项并触发 `playlist.move_up`
- **THEN** 顺序不变且不报错

### Requirement: 撤销移除

触发 `playlist.remove_track` 移除曲目后，5 秒内触发 `playlist.undo` SHALL 将最近移除的曲目恢复到原显示位置；即使歌单此前多次移除留下位置空洞，恢复后的顺序 SHALL 与原顺序一致，且歌单位置序列连续。触发 `playlist.move_down`/`playlist.move_up` 移动、`playlist.shuffle` 或 `playlist.sort` 重排后 5 秒内触发 `playlist.undo` SHALL 恢复操作前的完整曲目顺序并持久化，光标回到操作前选中的曲目，状态栏显示本地化顺序恢复提示。撤销记录 SHALL 按来源歌单隔离且只保留最近一次移除、移动、重排或排序；当前打开的歌单不是操作发生时的歌单、已超过 5 秒或歌单曲目顺序在操作后已被改变时，`playlist.undo` SHALL NOT 修改任何歌单，并提示撤销已过期。

#### Scenario: 撤销

- **WHEN** 用户移除一首曲目并在 5 秒内触发 `playlist.undo`
- **THEN** 该曲目回到原位置并显示恢复提示

#### Scenario: 多次移除后撤销原位

- **WHEN** 歌单为 A、B、C，先移除 A，再移除 C，然后在 5 秒内撤销 C
- **THEN** 歌单顺序为 B、C
- **AND** 各曲目 position 连续为 0、1

#### Scenario: 超时

- **WHEN** 超过 5 秒后触发 `playlist.undo`
- **THEN** 不再恢复并提示撤销已过期

#### Scenario: 跨歌单撤销不生效

- **WHEN** 用户在歌单 1 移除曲目后 5 秒内打开歌单 2 并按 `playlist.undo`
- **THEN** 歌单 1 与歌单 2 内容均不变
- **AND** 不发出恢复命令并提示撤销已过期

#### Scenario: 撤销歌单排序

- **WHEN** 歌单顺序为 A、B、C，用户触发 `playlist.sort` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为 A、B、C 并持久化
- **AND** 光标回到排序前选中的曲目并显示顺序恢复提示

#### Scenario: 撤销歌单随机重排

- **WHEN** 用户触发 `playlist.shuffle` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为重排前的完整顺序并持久化
- **AND** 显示顺序恢复提示

#### Scenario: 连续排序仅撤销最近一次

- **WHEN** 用户连续触发两次 `playlist.sort` 后在 5 秒内触发 `playlist.undo`
- **THEN** 歌单恢复到第二次排序之前的顺序

#### Scenario: 排序后歌单变更则撤销过期

- **WHEN** 用户触发 `playlist.sort` 后又移动或移除了歌单曲目，再触发 `playlist.undo`
- **THEN** 歌单保持当前顺序并提示撤销已过期

#### Scenario: 撤销歌单曲目移动

- **WHEN** 歌单顺序为 A、B、C，用户选中 B 触发 `playlist.move_down` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单顺序恢复为 A、B、C 并持久化
- **AND** 光标回到 B 并显示顺序恢复提示

#### Scenario: 越界移动不覆盖撤销记录

- **WHEN** 用户将歌单曲目下移后选中首项触发 `playlist.move_up`，再触发 `playlist.undo`
- **THEN** 歌单恢复到下移之前的顺序

### Requirement: 从选择浮层新建歌单

「添加到歌单」浮层中触发 `playlist.new` SHALL 进入新建流程，创建后自动把当前曲目加入新歌单；在新建流程输入态取消 SHALL 一次性关闭「添加到歌单」浮层并清除暂存的曲目目标与输入内容，SHALL NOT 停留在歌单选择列表。

#### Scenario: 新建并加入

- **WHEN** 用户在浮层触发 `playlist.new` 并输入名称回车
- **THEN** 新歌单创建
- **AND** 当前曲目被加入该歌单
- **AND** 浮层关闭并显示成功提示

#### Scenario: 取消新建关闭浮层

- **WHEN** 用户在「添加到歌单」浮层进入新建歌单输入态后按 `Esc`
- **THEN** 整个浮层关闭
- **AND** 暂存的新建曲目目标与输入内容被清空

### Requirement: 歌单计数一致性

歌单列表显示的曲目数量 SHALL 在列表加载时一次性获取；任何增删 SHALL 在不重新进入页面的情况下更新。

#### Scenario: 增删后计数

- **WHEN** 用户向当前歌单添加或移除曲目后返回列表
- **THEN** 该歌单计数立即反映新值

### Requirement: 重复添加处理

向歌单添加已存在的曲目 SHALL 不产生重复项，并提示该曲目已在歌单中。

#### Scenario: 重复添加

- **WHEN** 用户把已在歌单中的曲目再次加入
- **THEN** 歌单内容不变并显示已在歌单中的提示

### Requirement: 歌单重命名

触发 `playlist.rename` SHALL 让选中的歌单进入重命名输入态；旧重命名键 `r` SHALL NOT 触发重命名。提交时新名称 SHALL 去除首尾空白并保持歌单 ID、曲目与顺序不变；仅当新名称未被任何其他歌单占用且不等于保留名 `favorites`（不区分大小写）时才持久化。新名称为空、被其他歌单占用或为保留名时 SHALL NOT 修改任何歌单，并在状态栏显示本地化错误提示。重命名为该歌单当前名称 SHALL 视为成功且不改变数据。

#### Scenario: 重命名歌单

- **WHEN** 用户在歌单列表层选中歌单并触发 `playlist.rename`
- **THEN** 进入重命名输入态且原名称可编辑
- **AND** 提交后列表显示新名称

#### Scenario: 重命名冲突与保留名

- **WHEN** 已存在歌单 Highway，用户在歌单 Road 上提交新名称 `Highway`
- **THEN** 两个歌单名称均保持不变且状态栏显示本地化错误提示
- **WHEN** 用户提交新名称 `favorites` 或仅空白名称
- **THEN** 歌单名称保持不变且状态栏显示本地化错误提示

#### Scenario: 重命名为自身名称

- **WHEN** 用户把歌单 Road 重命名为 `Road`（或带首尾空白的 ` Road `）
- **THEN** 重命名成功且歌单名称仍为 `Road`

#### Scenario: 旧键不再重命名

- **WHEN** 用户在歌单列表层按 `r`
- **THEN** 不进入重命名输入态
- **AND** 歌单名称保持不变

#### Scenario: 输入期间列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.rename` 进入输入态并输入新名称，期间歌单列表刷新使光标指向歌单 B，随后提交
- **THEN** 被重命名的是歌单 A 而不是歌单 B

### Requirement: 喜欢操作目标一致

触发 `library.like` SHALL 作用于当前光标选中的曲目；SHALL NOT 因 scope 不同而改作用于正在播放的曲目。歌单列表层选中对象是歌单而非曲目，该 scope SHALL NOT 绑定 `library.like`。

#### Scenario: 歌单列表层不绑定喜欢动作

- **WHEN** 用户在歌单列表层按 `L`
- **THEN** 喜欢状态不变
- **AND** `L` 不出现在该页面的键位提示中

### Requirement: 追加位置唯一性

向歌单添加新曲目 SHALL 追加到当前歌单末尾；歌单中存在因移除而产生的位置空洞时，追加 SHALL NOT 复用已有位置或导致歌单顺序不稳定。

#### Scenario: 移除首项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 A 后追加 D
- **THEN** 歌单顺序为 B、C、D
- **AND** 三项的 position 互不相同

#### Scenario: 移除中间项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 B 后追加 D
- **THEN** 歌单顺序为 A、C、D
- **AND** 重进歌单后顺序保持

### Requirement: 孤儿引用清理与计数口径

歌单列表与单歌单计数 SHALL 只统计当前曲库中仍存在的曲目，与歌单曲目列表口径一致；曲库同步 prune 消失曲目时 SHALL 同步清理指向它们的歌单引用。

#### Scenario: 曲目移出曲库后的计数

- **WHEN** 歌单中包含 2 首曲目且其中 1 首从曲库删除并重新同步
- **THEN** 歌单计数显示为 1
- **AND** 歌单曲目列表只显示剩余的 1 首

#### Scenario: 孤儿引用不残留

- **WHEN** 曲库同步清理了已删除的曲目文件
- **THEN** 歌单引用表中不再保留该曲目的记录
- **AND** 重新添加同路径曲目不会被视为重复项

### Requirement: 添加到歌单浮层数据同步

「添加到歌单」浮层 SHALL 在歌单列表加载完成后自动显示最新歌单列表并保持光标有效；浮层确认添加或从浮层新建歌单 SHALL 作用于打开浮层时选中的曲目，而非浮层打开后光标可能变化的其他曲目。

#### Scenario: 延迟加载歌单后可选

- **WHEN** 应用启动时歌单尚未加载，用户在曲库选中曲目后打开「添加到歌单」浮层，随后歌单加载完成
- **THEN** 浮层立即显示加载完成的歌单列表
- **AND** 用户可选择其中一个歌单并成功加入当前曲目

#### Scenario: 浮层打开后锁定目标曲目

- **WHEN** 用户在曲目 A 上打开「添加到歌单」浮层，之后把列表光标移动到曲目 B 并在浮层中确认某个歌单
- **THEN** 加入歌单的是曲目 A 而不是曲目 B

### Requirement: 删除歌单确认锁定目标

歌单删除确认浮层 SHALL 锁定打开确认时选中的歌单：浮层显示该歌单名称，确认动作删除该歌单；浮层打开期间歌单列表刷新或光标变化 SHALL NOT 改变删除目标；取消动作不删除任何歌单。

#### Scenario: 浮层打开后列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.delete` 打开确认浮层，随后歌单列表刷新使光标指向歌单 B，用户按 Enter 确认
- **THEN** 被删除的是歌单 A 而不是歌单 B
- **AND** 确认浮层显示的名称始终为歌单 A

#### Scenario: 取消删除

- **WHEN** 确认浮层显示时用户按 Esc
- **THEN** 没有任何歌单被删除且浮层关闭

### Requirement: 歌单列表翻页

歌单列表层 SHALL 支持通过 `nav.page_down` / `nav.page_up`（`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）按一个视口高度在歌单间移动光标，与曲目列表、分组视图和队列浮层保持一致；空歌单列表时动作 SHALL 无效果。

#### Scenario: 向下翻页

- **WHEN** 歌单列表有多于一个视口高度的歌单且光标位于首项，用户触发 `nav.page_down`
- **THEN** 光标下移一个视口高度的歌单行数
- **AND** 选中行滚动文本同步为新选中的歌单

#### Scenario: 边界夹紧

- **WHEN** 歌单数量不足一个视口高度，用户触发 `nav.page_down` 或再对首项触发 `nav.page_up`
- **THEN** 光标分别夹紧到最后一个或第一个歌单

#### Scenario: 空歌单列表

- **WHEN** 歌单列表为空时用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 列表状态不变且不报错

### Requirement: 歌单列表跑马灯宽度与计数列一致

歌单列表选中行的跑马灯可用宽度 SHALL 与 `renderPlaylistListLevel` 使用的中间列宽度一致（总内宽减去左侧图标列 2 与右侧计数列宽度，计数列最小 4 列）；右侧计数列 SHALL 在面板宽度不足时收缩并截断其计数文本（不宽于列宽，必要时以省略号结尾），保证每行可见宽度不超过面板内宽且不换行，使计数较宽时选中歌单名仍能完整滚动显示而不被截断或溢出。

#### Scenario: 宽计数列的跑马灯

- **WHEN** 歌单列表中存在曲目数使计数列缓存宽度大于 8（例如 1234 首），选中一个名称长度超过中间列宽的歌单并触发跑马灯 tick
- **THEN** 跑马灯按与渲染一致的中间列宽度滚动
- **AND** 选中行名称可完整滚动显示，不超出面板宽度

#### Scenario: 窄面板下的歌单列表行

- **WHEN** 终端或面板较窄（例如面板内宽 12 列）且歌单列表中存在曲目数较多的歌单
- **THEN** 每行保持在单行内，行可见宽度不超过面板内宽
- **AND** 右侧计数文本被截断到列宽以内（必要时以 `…` 结尾），不折行到下一行

### Requirement: 歌单列表顺序稳定

歌单列表 SHALL 默认按创建时间升序排列，内置收藏歌单 SHALL 固定在首位；创建时间相同（同一秒内创建或多个历史记录时间戳相等）时 SHALL 按插入顺序稳定排列，多次加载结果一致。歌单列表层触发 `playlist.list_move_down` / `playlist.list_move_up` SHALL 将选中歌单在收藏之外的列表中下移 / 上移一位并立即持久化，光标 SHALL 跟随被移动的歌单；首项上移与末项下移 SHALL 无效果；内置收藏歌单 SHALL NOT 被移动。列表过滤生效时移动 SHALL 作用于光标对应的真实歌单，且光标保持在过滤结果内的该歌单上。新建歌单 SHALL 追加到列表末尾。

#### Scenario: 同秒创建顺序稳定

- **WHEN** 用户在同一秒内依次创建歌单 A、B、C，并多次加载歌单列表
- **THEN** 每次返回顺序均为 A、B、C
- **AND** 收藏歌单仍在列表首位

#### Scenario: 跨重启顺序不变

- **WHEN** 多个歌单的创建时间相同，用户重启应用后重新加载歌单列表
- **THEN** 歌单列表顺序与重启前一致

#### Scenario: 下移与上移

- **WHEN** 用户在歌单列表层选中第二个歌单触发 `playlist.list_move_down`，随后选中它触发 `playlist.list_move_up`
- **THEN** 歌单先后移到第三位再回到原位
- **AND** 重启应用后顺序保持

#### Scenario: 边界与收藏

- **WHEN** 用户选中收藏歌单或首位歌单触发 `playlist.list_move_up`，或选中末位歌单触发 `playlist.list_move_down`
- **THEN** 歌单列表顺序不变且不报错
- **AND** 收藏歌单始终位于首位

#### Scenario: 过滤态移动真实歌单

- **WHEN** 歌单列表过滤生效且光标指向某匹配歌单，用户触发 `playlist.list_move_down`
- **THEN** 被移动的是该歌单在完整列表中的真实位置
- **AND** 光标仍停留在该歌单

### Requirement: 重扫刷新歌单视图

曲库重扫完成后，歌单列表曲目数 SHALL 重新加载以反映最新曲库；若用户当前位于歌单曲目层级，该歌单的曲目列表 SHALL 重新加载并移除已不在曲库中的曲目，光标保持有效；Local Tab 且歌单尚未加载时 SHALL NOT 额外触发歌单加载。

#### Scenario: 歌单曲目层级重扫

- **WHEN** 用户打开某歌单的曲目层级，磁盘上其中一首曲目被删除后触发曲库重扫
- **THEN** 重扫完成后该歌单曲目列表不再包含已删除曲目
- **AND** 光标保持有效且歌单计数同步更新

#### Scenario: 歌单列表计数重扫

- **WHEN** 歌单列表已加载，用户重扫曲库后有曲目被移除
- **THEN** 歌单列表显示的曲目数随重新加载更新

### Requirement: 打开歌单时清除旧曲目

在歌单列表层打开一个歌单时，界面 SHALL 在目标歌单曲目加载完成前不显示上一次打开歌单的缓存曲目：进入曲目层级前 SHALL 清空已缓存的歌单曲目与选中行文本，加载完成后再以目标歌单曲目替换。

#### Scenario: 切换打开另一个歌单

- **WHEN** 用户曾打开歌单 A 并看到其曲目列表，返回歌单列表后立即打开歌单 B
- **THEN** 在歌单 B 的曲目加载完成前不显示歌单 A 的曲目
- **AND** 加载完成后显示歌单 B 的曲目

### Requirement: 添加到歌单浮层导航

「添加到歌单」浮层 SHALL 支持逐行移动、跳到首项（`g`）、跳到末项（`G`）与按浮层可见正文高度整页翻页（`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）；光标 SHALL 始终限制在已加载歌单范围内并保持选中项可见。

#### Scenario: 浮层首尾跳转

- **WHEN** 「添加到歌单」浮层已加载多个歌单且用户按 `G` 或 `g`
- **THEN** 光标分别跳到最后一个与第一个歌单
- **AND** 选中项保持可见

#### Scenario: 浮层整页翻页

- **WHEN** 「添加到歌单」浮层歌单数量超过一个可见正文高度且用户按 `PgDn` 或 `PgUp`
- **THEN** 光标按可见正文高度向下或向上移动
- **AND** 光标始终限制在有效范围内且选中项可见

### Requirement: 歌单曲目搜索

歌单曲目层级 SHALL 支持与本地曲库相同的 `/` 实时搜索：在 playlist.tracks 作用域触发 `library.search` 打开搜索输入框，输入内容按共享搜索语义（大小写不敏感、支持 `s:` `a:` `t:` `f:` 前缀）过滤当前歌单的曲目列表；`Enter` 播放过滤结果中光标选中的曲目并关闭输入；`Esc` 或 `clear_filter` 清除查询并恢复完整歌单且光标还原到正在播放的曲目（若存在）。搜索输入关闭后，过滤条件 SHALL 在头部显示查询词与 `library.clear_filter` 键位提示；无结果时显示包含查询词的空态与清除提示。歌单内容变化（添加、移除、撤销、重扫）后过滤结果 SHALL 同步更新；离开歌单曲目层级 SHALL 清空歌单内搜索状态。

#### Scenario: 在歌单中输入搜索

- **WHEN** 用户在歌单曲目层级按 `/` 并输入 `blue`
- **THEN** 列表只显示当前歌单中标题、艺术家或专辑包含 `blue` 的曲目
- **AND** 本地曲库的过滤状态不受影响

#### Scenario: 播放搜索结果

- **WHEN** 用户在歌单搜索结果按 `Enter`
- **THEN** 播放选中曲目
- **AND** 列表仍只显示匹配结果且头部显示过滤 chip

#### Scenario: 清除歌单搜索

- **WHEN** 用户在歌单搜索结果中触发 `library.clear_filter` 或按 `Esc`
- **THEN** 查询清空并恢复完整歌单
- **AND** 光标定位到正在播放的曲目（若在歌单中）

#### Scenario: 歌单搜索无结果

- **WHEN** 用户在歌单曲目层级搜索不存在的关键词
- **THEN** 显示包含查询词的空态与清除提示

#### Scenario: 歌单内容变化后刷新过滤

- **WHEN** 歌单搜索生效时，当前歌单的曲目被添加或移除
- **THEN** 过滤结果随最新歌单内容重新计算

#### Scenario: 离开歌单层级清除搜索

- **WHEN** 歌单搜索生效时用户返回歌单列表或切换 Tab
- **THEN** 歌单内搜索状态被清空，再次进入歌单时显示完整曲目

### Requirement: 歌单列表搜索

歌单列表层 SHALL 支持 `/` 搜索：触发 `library.search` 打开搜索输入框，输入内容按歌单显示名称（大小写不敏感子串；收藏歌单使用当前语言本地化名称）实时过滤歌单列表；查询 SHALL 按空白切分为多个词项且所有词项须同时命中（AND），双引号包裹的短语按整体匹配；`Enter` 打开过滤后光标选中的歌单并关闭输入；`Esc` 或 `library.clear_filter` 清空查询并恢复完整歌单列表，光标还原到此前选中的歌单。搜索输入关闭后过滤条件 SHALL 在头部显示查询词与 `library.clear_filter` 键位提示；无匹配结果时 SHALL 显示包含查询词的空态与清除提示。歌单列表过滤状态 SHALL 独立于歌单曲目层过滤与本地曲库过滤，不修改歌单数据本身；歌单列表刷新（创建、删除、重命名、重扫）后过滤结果 SHALL 与最新歌单同步并夹紧光标。

#### Scenario: 过滤歌单列表

- **WHEN** 用户在歌单列表层按 `/` 并输入 `night`
- **THEN** 列表只显示显示名称包含 `night` 的歌单
- **AND** 本地曲库与歌单曲目层的过滤状态不受影响

#### Scenario: 过滤后打开歌单

- **WHEN** 用户在歌单列表过滤结果中移动光标并按 `Enter`
- **THEN** 打开光标对应的真实歌单
- **AND** 搜索输入关闭且列表过滤被清空

#### Scenario: 清除歌单列表过滤

- **WHEN** 用户在歌单列表过滤激活时按 `Esc` 或触发 `library.clear_filter`
- **THEN** 查询清空并恢复完整歌单列表
- **AND** 光标还原到过滤前选中的歌单

#### Scenario: 歌单列表无结果

- **WHEN** 用户在歌单列表层搜索不存在的名称
- **THEN** 显示包含查询词的空态与清除提示

#### Scenario: 过滤 chip 可见

- **WHEN** 用户关闭搜索输入但列表过滤仍生效
- **THEN** 列表头部显示查询词与 `library.clear_filter` 键位提示

#### Scenario: 列表刷新后同步过滤

- **WHEN** 歌单列表过滤生效时歌单被重命名、删除或重扫刷新
- **THEN** 过滤结果按最新歌单重新计算并夹紧光标

#### Scenario: 歌单列表多词过滤

- **WHEN** 用户在歌单列表层输入以空白分隔的多个词项（例如 `night owl`）
- **THEN** 仅显示名称同时包含所有词项的歌单
- **AND** 只包含其中一部分词项的歌单不显示

#### Scenario: 歌单列表引号短语

- **WHEN** 用户输入带引号的短语（例如 `"night drive"`）
- **THEN** 仅显示名称包含该连续短语的歌单且引号不参与匹配

### Requirement: 复制歌单

歌单列表层触发 `playlist.duplicate` SHALL 复制光标选中的歌单：新歌单名称由源名称追加本地化无关的 `(copy)` 后缀生成，若已存在同名歌单 SHALL 依次使用 `(copy 2)`、`(copy 3)` 等后缀直到不重名；新歌单 SHALL 包含源歌单中仍存在于曲库的全部曲目并保持原顺序与连续位置编号，新歌单创建后 SHALL 立即出现在歌单列表并持久化，光标 SHALL 定位到新副本，状态栏显示包含新名称的本地化成功提示。内置收藏歌单 SHALL 可被复制为普通歌单。空歌单列表或无有效光标时触发 SHALL 无操作。

#### Scenario: 复制歌单

- **WHEN** 歌单列表含歌单 Road（曲目 A、B、C），用户选中它触发 `playlist.duplicate`
- **THEN** 创建新歌单 Road (copy)，顺序包含 A、B、C
- **AND** 光标位于 Road (copy) 且状态栏显示复制成功提示

#### Scenario: 重名后缀

- **WHEN** 歌单列表中已存在 Road 与 Road (copy)，用户再次复制 Road
- **THEN** 新歌单命名为 Road (copy 2)

#### Scenario: 复制收藏歌单

- **WHEN** 用户选中内置收藏歌单触发 `playlist.duplicate`
- **THEN** 创建一个普通歌单副本，包含收藏歌单中的曲目

### Requirement: 歌单导出 M3U

歌单列表层触发 `playlist.export_m3u` SHALL 将光标选中的歌单（列表过滤生效时为显示光标对应的真实歌单）导出为 M3U 文件：文件首行为 `#EXTM3U`，之后每首曲目依次写出一行 `#EXTINF:<时长秒数>,<艺术家 - 标题>`（艺术家为空时仅标题）与一行文件路径；导出包含仍存在于曲库的全部曲目并保持歌单顺序，空歌单也导出仅含文件头的文件。默认导出位置 SHALL 为数据目录下 `exports/<安全化歌单名>.m3u`，文件名中的路径分隔符与控制字符 SHALL 被替换为 `_`，同名文件 SHALL 被覆盖；写入 SHALL 采用临时文件加替换的原子方式。导出完成后状态栏 SHALL 显示包含导出路径的本地化瞬态提示（2 秒自动清除）；失败时显示本地化错误提示。导出 SHALL NOT 修改歌单内容或播放状态。

#### Scenario: 导出歌单

- **WHEN** 歌单选中的歌单包含曲目 A、B，用户触发 `playlist.export_m3u`
- **THEN** 数据目录的 `exports/<歌单名>.m3u` 文件包含 `#EXTM3U`、两行 `#EXTINF` 与两行曲目路径，顺序为 A、B
- **AND** 状态栏显示包含导出路径的本地化成功提示

#### Scenario: 空歌单导出

- **WHEN** 用户对空歌单触发 `playlist.export_m3u`
- **THEN** 导出文件只包含 `#EXTM3U` 头
- **AND** 状态栏显示成功提示

#### Scenario: 文件名安全化

- **WHEN** 歌单名称包含 `/`、`\` 或控制字符
- **THEN** 导出文件名中的这些字符替换为 `_`
- **AND** 文件仍然创建成功

#### Scenario: 过滤态导出真实歌单

- **WHEN** 歌单列表过滤生效且光标指向某匹配歌单，用户触发 `playlist.export_m3u`
- **THEN** 导出的是该歌单在完整列表中的真实歌单

### Requirement: M3U 导入

歌单列表层触发 `playlist.import_m3u` SHALL 进入 M3U 文件路径输入态，提交后解析该 M3U 文件（忽略空行与 `#` 开头的注释/扩展行，每行曲目路径去重并按相对文件目录解析为绝对路径）并创建新歌单：名称取自文件名（去掉扩展名），若已存在同名歌单 SHALL 依次使用 ` <n>` 后缀（2、3…）直到不重名；新歌单 SHALL 包含曲库中路径与 M3U 条目匹配的曲目并保持 M3U 顺序，未匹配路径忽略，命中数为 0 时仍创建空歌单。导入成功后歌单列表 SHALL 刷新并聚焦新歌单，状态栏显示包含命中曲目数与歌单名的本地化成功提示；文件不存在或无法解析时状态栏显示本地化错误提示且不创建歌单。输入态取消 SHALL 退出输入且不创建歌单。

#### Scenario: 导入 M3U 创建歌单

- **WHEN** 用户在歌单列表层触发 `playlist.import_m3u` 并输入包含曲目 A、B 路径的 M3U 文件路径后回车
- **THEN** 创建以文件基名为名的新歌单，按顺序包含 A、B
- **AND** 光标位于新歌单且状态栏显示导入成功提示

#### Scenario: 相对路径与未匹配条目

- **WHEN** M3U 文件使用相对路径且包含一条曲库中不存在的路径
- **THEN** 相对路径按 M3U 文件所在目录解析后匹配曲库曲目
- **AND** 不存在的路径被忽略且命中数只统计匹配曲目

#### Scenario: 同名歌单后缀

- **WHEN** 歌单列表已存在同名歌单且用户再次导入同名 M3U 文件
- **THEN** 新歌单名称使用数字后缀（如 `Mix (2)`）

#### Scenario: 导入失败

- **WHEN** 用户输入不存在的 M3U 文件路径
- **THEN** 状态栏显示本地化导入失败提示
- **AND** 不创建新歌单

### Requirement: 歌单随机重排

歌单曲目层级触发 `playlist.shuffle` SHALL 将当前歌单曲目顺序随机打乱并立即持久化：重排后的歌单 SHALL 包含与重排前完全相同的曲目集合，所有曲目位置编号 SHALL 保持连续；歌单曲目不超过 1 首或歌单不存在时触发 SHALL 无效果且不报错。重排前存在搜索过滤时 SHALL 先清除过滤再重排，光标 SHALL 复位到首项；完成后状态栏 SHALL 显示包含曲目数的本地化瞬态提示（2 秒自动清除）。重排 SHALL NOT 影响正在播放的曲目、播放队列或其他歌单。

#### Scenario: 随机重排歌单

- **WHEN** 歌单包含 5 首曲目，用户在歌单曲目层级触发 `playlist.shuffle`
- **THEN** 歌单仍包含相同的 5 首曲目且位置编号连续
- **AND** 状态栏显示随机重排提示
- **AND** 重启应用后顺序保持

#### Scenario: 过滤态重排清除过滤

- **WHEN** 歌单曲目层搜索过滤生效时用户触发 `playlist.shuffle`
- **THEN** 搜索过滤被清除并显示完整歌单的随机顺序
- **AND** 光标位于首项

#### Scenario: 空歌单或单曲无操作

- **WHEN** 歌单为空或只有 1 首曲目时用户触发 `playlist.shuffle`
- **THEN** 歌单顺序不变且不报错

### Requirement: 歌单曲目排序

歌单曲目层级触发 `playlist.sort` SHALL 按与本地曲库相同的顺序循环切换排序方式（艺术家/专辑、标题、专辑、年份、时长、格式、最近添加、曲风、播放次数），并将排序后的曲目顺序持久化到歌单：排序后的歌单 SHALL 包含与排序前相同的曲目集合，所有位置编号 SHALL 保持连续；歌单为空或没有有效曲目时 SHALL 无操作。排序前若存在歌单搜索过滤 SHALL 先清除过滤；光标 SHALL 跟随排序前选中的曲目（仍可见时）。完成后状态栏 SHALL 显示本地化的排序名称瞬态提示（2 秒自动清除）。歌单排序 SHALL NOT 影响本地曲库的排序方式或持久化值，也 SHALL NOT 影响播放队列与其他歌单。

#### Scenario: 按标题排序歌单

- **WHEN** 歌单包含多首曲目，用户在歌单曲目层级触发 `playlist.sort` 切换到标题排序
- **THEN** 歌单曲目按标题（大小写不敏感）重新排列并持久化
- **AND** 重启应用后歌单保持新顺序
- **AND** 状态栏显示排序名称提示

#### Scenario: 循环切换排序方式

- **WHEN** 用户连续多次触发 `playlist.sort`
- **THEN** 排序方式按艺术家/专辑、标题、专辑、年份、时长、格式的顺序循环切换
- **AND** 本地曲库的排序方式与持久化值保持不变

#### Scenario: 过滤态排序清除过滤

- **WHEN** 歌单曲目层搜索过滤生效时用户触发 `playlist.sort`
- **THEN** 搜索过滤被清除并显示排序后的完整歌单
- **AND** 光标位于排序前选中的曲目

#### Scenario: 空歌单无操作

- **WHEN** 歌单为空时用户触发 `playlist.sort`
- **THEN** 歌单保持不变且不报错

### Requirement: 歌单列表整单入队

歌单列表层级触发 `queue.playlist_append` SHALL 把光标选中歌单（含收藏歌单）的全部有效曲目按歌单顺序追加到播放队列尾部；触发 `queue.playlist_play_next` SHALL 把同样曲目按歌单顺序插到队首（整张歌单在队首保持原顺序）。已在队列中的曲目 SHALL 跳过且不改变队列中已有曲目的顺序；已从曲库缺失的曲目 SHALL 跳过。歌单没有可入队曲目时 SHALL 不改动队列并显示本地化空歌单提示；全部曲目已在队列中时 SHALL 不改动队列并显示本地化提示；至少加入一首时状态栏 SHALL 显示包含加入数量与歌单名的本地化瞬态提示（2 秒自动清除）。过滤生效时 SHALL 作用于显示光标对应的真实歌单。

#### Scenario: 整单追加到队尾

- **WHEN** 队列已有曲目，用户在歌单列表层对包含 3 首曲目的歌单触发 `queue.playlist_append`
- **THEN** 队列尾部按歌单顺序追加这 3 首曲目
- **AND** 状态栏显示包含 3 与歌单名的提示

#### Scenario: 整单下一首播放保持顺序

- **WHEN** 队列已有曲目，用户触发 `queue.playlist_play_next`
- **THEN** 歌单曲目按原顺序插入队列最前面，原有队列项顺序不变

#### Scenario: 跳过已在队列中的曲目

- **WHEN** 歌单中部分曲目已在队列中时用户触发入队动作
- **THEN** 只加入尚未在队列中的曲目
- **AND** 全部已在队列中时队列不变并显示已全部在队列的提示

#### Scenario: 空歌单与过滤态

- **WHEN** 光标选中空歌单或在列表过滤下选中匹配的歌单后触发入队
- **THEN** 空歌单不改动队列并显示空歌单提示
- **AND** 过滤态下加入的是显示光标指向的真实歌单曲目

### Requirement: 歌单列表整单播放

歌单列表层级触发 `playlist.play` SHALL 把光标选中歌单（含收藏歌单）的有效曲目作为当前播放列表并从歌单首项开始播放：播放器 `filteredIdxs` SHALL 替换为该歌单曲目顺序且随机序列失效；列表过滤生效时 SHALL 先清除过滤并作用于显示光标对应的真实歌单。歌单为空或没有有效曲目时 SHALL 保持当前播放不变并显示本地化错误提示。播放整单 SHALL NOT 退出歌单列表层级。

#### Scenario: 从歌单列表播放整单

- **WHEN** 用户在歌单列表层对包含曲目 A、B 的歌单触发 `playlist.play`
- **THEN** 当前播放列表变为 A、B 并开始播放 A
- **AND** 用户仍停留在歌单列表层级

#### Scenario: 过滤态播整单

- **WHEN** 歌单列表搜索过滤生效时用户触发 `playlist.play`
- **THEN** 列表过滤被清除并播放显示光标对应歌单的首项

#### Scenario: 空歌单不播放

- **WHEN** 光标选中空歌单时用户触发 `playlist.play`
- **THEN** 当前播放状态不变并显示本地化错误提示

### Requirement: 导出过滤后的歌单

歌单列表层触发 `playlist.export_filtered` SHALL 在列表搜索过滤生效时，把过滤结果中的每个匹配歌单分别导出为 `<数据目录>/exports/<安全化歌单名>.m3u`（与 `playlist.export_m3u` 相同格式），文件名冲突时依次追加数字后缀避免覆盖；过滤未生效时 SHALL 导出光标选中的单个歌单。导出完成后状态栏 SHALL 显示包含歌单数量与目标目录的本地化瞬态提示（2 秒自动清除）；过滤结果为空时 SHALL 不改动任何文件并显示本地化无匹配提示；写出失败时 SHALL 显示本地化错误提示。导出 SHALL NOT 修改歌单数据、列表过滤或光标位置。

#### Scenario: 过滤态批量导出

- **WHEN** 歌单列表过滤生效且匹配 2 个歌单时用户触发 `playlist.export_filtered`
- **THEN** exports 目录下生成 2 个对应 M3U 文件，内容与各自单歌单导出一致
- **AND** 状态栏显示导出数量与目录

#### Scenario: 无过滤时导出选中歌单

- **WHEN** 歌单列表没有过滤时用户触发 `playlist.export_filtered`
- **THEN** 仅导出光标选中的歌单

#### Scenario: 文件名冲突与空结果

- **WHEN** 目标文件已存在或过滤没有匹配歌单时用户触发 `playlist.export_filtered`
- **THEN** 已存在文件不被覆盖（新文件使用数字后缀）
- **AND** 空结果时不写文件并显示无匹配提示

### Requirement: 撤销删除歌单

歌单删除确认后 5 秒内，歌单列表层触发 `playlist.undo_delete` SHALL 恢复被删除的歌单：名称、原歌单 ID、手动顺序位置与全部曲目顺序 SHALL 恢复并持久化，光标 SHALL 定位到恢复的歌单，状态栏显示本地化恢复提示。超过 5 秒、没有撤销记录或该歌单 ID 已重新存在时 SHALL 不写库并显示本地化撤销已过期提示；删除收藏歌单已被禁止，不产生撤销记录。撤销记录与歌单列表移动共用同一 5 秒槽位：只保留最近一次删除或移动，新的操作覆盖旧记录。

#### Scenario: 删除后撤销恢复歌单

- **WHEN** 用户确认删除包含曲目 A、B 的歌单并在 5 秒内触发 `playlist.undo_delete`
- **THEN** 该歌单以原名称、原列表位置与曲目 A、B 的顺序重新出现
- **AND** 光标定位到恢复的歌单且状态栏显示恢复提示

#### Scenario: 超过 5 秒不恢复

- **WHEN** 删除歌单 5 秒后触发 `playlist.undo_delete`
- **THEN** 歌单不被恢复且状态栏提示撤销已过期

#### Scenario: 没有撤销记录

- **WHEN** 此前未删除歌单时触发 `playlist.undo_delete`
- **THEN** 歌单列表不变且状态栏提示撤销已过期

#### Scenario: 撤销记录被新的删除覆盖

- **WHEN** 用户删除歌单 1 后在 5 秒内又删除歌单 2 并触发 `playlist.undo_delete`
- **THEN** 只恢复歌单 2，歌单 1 保持删除状态

### Requirement: 撤销歌单列表移动

歌单列表层触发 `playlist.list_move_down` / `playlist.list_move_up` 后 5 秒内，触发 `playlist.undo_delete` SHALL 将收藏之外歌单的顺序恢复为移动前的完整顺序并持久化，光标 SHALL 定位到被移动的歌单，状态栏显示本地化顺序恢复提示。超过 5 秒、没有撤销记录或歌单列表顺序在移动后已被改变（再次移动、删除、新建、导入、复制）时 SHALL 不修改任何歌单并显示本地化撤销已过期提示。撤销记录只保留最近一次移动或删除，新的操作覆盖旧记录。

#### Scenario: 撤销移动恢复顺序

- **WHEN** 歌单列表为 Favorites、A、B、C，用户选中 B 触发 `playlist.list_move_down` 后 5 秒内触发 `playlist.undo_delete`
- **THEN** 歌单顺序恢复为 Favorites、A、B、C 并持久化
- **AND** 光标定位到 B 且状态栏显示顺序恢复提示

#### Scenario: 连续移动只撤销最近一次

- **WHEN** 用户连续两次触发 `playlist.list_move_down` 后在 5 秒内触发 `playlist.undo_delete`
- **THEN** 歌单顺序恢复到第二次移动之前的状态

#### Scenario: 移动后列表变更则撤销过期

- **WHEN** 用户移动歌单后新建或删除了另一个歌单，再触发 `playlist.undo_delete`
- **THEN** 歌单顺序保持不变且状态栏提示撤销已过期

#### Scenario: 移动撤销超时与无记录

- **WHEN** 移动歌单 5 秒后或在从未移动或删除歌单时触发 `playlist.undo_delete`
- **THEN** 歌单列表不变且状态栏提示撤销已过期

### Requirement: 分组视图整组加入歌单

专辑/艺术家分组视图作用域（group）中触发 `library.add_group_to_playlist` SHALL 打开「添加到歌单」浮层并以选中分组的全部曲目（按分组视图内顺序）为目标：浮层导航、取消与新建流程与单曲加入一致；确认选择已有歌单时 SHALL 按组内顺序把分组全部曲目追加到该歌单末尾（已存在于歌单的曲目跳过），状态栏显示包含加入数量与歌单名的本地化瞬态提示；选择新建歌单（`playlist.new` 并输入名称）SHALL 创建新歌单并一次性加入整组曲目。分组为空或没有仍存在于曲库的曲目时触发 SHALL 无操作。整组加入 SHALL NOT 影响当前播放、播放队列或歌单顺序之外的歌单数据；取消浮层 SHALL NOT 修改任何歌单。

#### Scenario: 整组加入已有歌单

- **WHEN** 用户在专辑分组视图选中包含 3 首曲目的专辑并触发 `library.add_group_to_playlist`，在浮层选择已有歌单 Mix 回车
- **THEN** 该专辑的 3 首曲目按分组顺序追加到 Mix 末尾
- **AND** 状态栏显示加入数量与 Mix

#### Scenario: 跳过已在歌单的曲目

- **WHEN** 分组中部分曲目已存在于目标歌单
- **THEN** 已在歌单的曲目被跳过且不重复，其余曲目按顺序追加

#### Scenario: 整组加入新建歌单

- **WHEN** 用户在浮层触发 `playlist.new` 输入名称回车
- **THEN** 创建新歌单并加入分组的全部曲目
- **AND** 浮层关闭并显示创建提示

#### Scenario: 空分组无操作

- **WHEN** 选中的分组没有曲目
- **THEN** 不打开浮层且不修改任何歌单

### Requirement: 浮层曲目加入歌单

队列浮层、最近播放浮层与最常播放浮层中触发 `library.add_to_playlist` SHALL 以光标选中行（过滤生效时为显示行）对应的曲目为目标打开「添加到歌单」浮层：浮层导航、取消与新建流程与单曲加入一致；确认选择已有歌单时 SHALL 把该曲目追加到歌单末尾（已在歌单中则显示重复提示且不重复添加），选择新建歌单（`playlist.new` 并输入名称）SHALL 创建新歌单并加入该曲目。队列浮层选中条目在曲库中缺失时 SHALL 显示缺失曲目提示且不打开浮层；最近播放与最常播放浮层选中曲目不在曲库时触发 SHALL 无操作。取消浮层 SHALL NOT 修改任何歌单，加入歌单 SHALL NOT 改变队列顺序、播放状态或历史记录。

#### Scenario: 队列浮层加入选中条目

- **WHEN** 队列浮层光标位于某首仍在曲库的曲目且用户触发 `library.add_to_playlist`，在浮层选择歌单 Mix 回车
- **THEN** 该曲目追加到 Mix 末尾并显示加入提示

#### Scenario: 队列浮层缺失条目

- **WHEN** 队列浮层光标位于已从曲库缺失的条目且用户触发 `library.add_to_playlist`
- **THEN** 显示缺失曲目提示且不打开添加到歌单浮层

#### Scenario: 最近播放与最常播放浮层加入

- **WHEN** 最近播放或最常播放浮层光标位于某首曲目且用户触发 `library.add_to_playlist`
- **THEN** 打开以该曲目为目标的添加浮层，确认后追加到所选歌单，新建流程同样可用

#### Scenario: 取消不改歌单

- **WHEN** 用户在添加浮层按 Esc 取消
- **THEN** 浮层关闭且不修改任何歌单

### Requirement: 歌单列表总时长

歌单列表右侧列 SHALL 在该歌单仍有曲目且曲目总时长大于零时，在曲目计数后以 ` · ` 分隔显示总时长（格式 `mm:ss`，一小时及以上为 `h:mm:ss`），总时长 SHALL 只统计仍存在于曲库中的曲目（缺失曲目的歌单关联不计入），空歌单或全部曲目时长均为零时 SHALL 保持仅显示计数的既有样式。列宽缓存 SHALL 计入时长后缀，使各行右列对齐；终端过窄时 SHALL 按现有列收缩与截断逻辑处理而不换行、不超出面板宽度。

#### Scenario: 歌单行显示计数与时长

- **WHEN** 歌单 Late Night 含 2 首总时长 45:00 的曲目
- **THEN** 歌单列表该行右列显示 `2 tracks · 45:00`（或对应本地化计数文本）

#### Scenario: 一小时以上总时长

- **WHEN** 歌单含总时长 1 小时 2 分 3 秒的曲目
- **THEN** 右列显示 `· 1:02:03` 后缀

#### Scenario: 空歌单或零时长保持原样

- **WHEN** 歌单为空或其曲目时长均为零
- **THEN** 右列只显示曲目计数，不追加时长后缀

#### Scenario: 缺失曲目不计入

- **WHEN** 歌单关联的某曲目已从曲库删除
- **THEN** 计数与总时长均不计入该曲目

### Requirement: 新建歌单后聚焦新歌单

在歌单列表层提交非空名称新建歌单，或在“加入歌单”浮层内联新建歌单后，歌单列表 SHALL 立即包含新歌单并把光标定位到新歌单（歌单列表过滤生效时 SHALL 定位到过滤结果中的对应显示位置；新歌单不匹配过滤时 SHALL 夹紧光标到有效范围）；名称为空白时 SHALL NOT 创建歌单且不改变光标。创建失败 SHALL NOT 修改歌单列表或光标。

#### Scenario: 列表层新建后聚焦

- **WHEN** 歌单列表含 Alpha 与 Beta 且光标位于 Alpha，用户按 `N` 输入 `Gamma` 并提交
- **THEN** 列表包含 Gamma 且光标位于 Gamma 所在行

#### Scenario: 过滤生效时新建

- **WHEN** 歌单列表过滤显示 Alpha 与 Gamma 时新建歌单 Gamma2（匹配过滤词）
- **THEN** 光标定位到 Gamma2 在过滤结果中的行

#### Scenario: 空白名称不创建

- **WHEN** 用户在新建输入态提交仅空白名称
- **THEN** 不创建歌单且光标保持不变

### Requirement: 新建歌单唯一命名

在歌单列表层新建歌单或在“加入歌单”浮层内联新建歌单时，SHALL 去除名称首尾空白；若已存在同名歌单 SHALL 依次追加 ` (2)`、` (3)` 等后缀直到唯一；名称为保留名 `favorites`（不区分大小写）或仅空白时 SHALL NOT 创建歌单并在状态栏显示本地化错误提示。成功时状态栏提示 SHALL 包含实际使用的歌单名。

#### Scenario: 重名自动后缀

- **WHEN** 已存在歌单 Road，用户新建歌单并提交名称 `Road`
- **THEN** 创建名为 `Road (2)` 的新歌单，光标定位到它，状态栏提示包含 `Road (2)`

#### Scenario: 保留名与空白拒绝

- **WHEN** 用户新建歌单提交 `Favorites` 或仅空白名称
- **THEN** 不创建歌单且状态栏显示本地化错误提示

#### Scenario: 浮层内联新建重名

- **WHEN** 已存在歌单 Mix，用户在“加入歌单”浮层内联新建名称为 `Mix`
- **THEN** 创建 `Mix (2)` 并把当前曲目加入 `Mix (2)`，提示包含实际名称

### Requirement: 歌单曲目去重

歌单曲目层触发 `playlist.dedupe` SHALL 按与 CLI `--dedupe-playlist` 相同的规则移除重复歌曲（小写艺术家/专辑/标题身份，保留最高音质副本，音质相同时保留首次出现），并写回新的歌单顺序；触发时 SHALL 先清除歌单搜索过滤，光标定位到保留曲目，状态栏显示包含移除数量与歌单名的本地化瞬态提示（2 秒自动清除）。歌单为空、只有 1 首或没有重复时触发 SHALL 无操作且不显示提示。去重后 5 秒内触发 `playlist.undo` SHALL 恢复去重前的完整曲目顺序与光标；歌单随后被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。去重 SHALL NOT 影响当前播放、队列或其他歌单。

#### Scenario: 去除重复歌曲

- **WHEN** 歌单 Road 含同一歌曲的 MP3 与 FLAC 两个副本及其它曲目，用户在歌单曲目层触发 `playlist.dedupe`
- **THEN** 重复歌曲只保留最高音质副本，其余重复项被移除，歌单顺序写回且状态栏显示移除数量

#### Scenario: 无可去重项

- **WHEN** 歌单没有重复歌曲或只有 1 首曲目时触发 `playlist.dedupe`
- **THEN** 歌单不变且状态栏不显示提示

#### Scenario: 撤销去重

- **WHEN** 用户触发 `playlist.dedupe` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单恢复去重前的完整曲目顺序与光标

### Requirement: 歌单曲目反转

歌单曲目层级（playlist.tracks）的 `playlist.reverse`（`V`）SHALL 把当前歌单的曲目顺序反转并写回持久化歌单，清空活跃的曲目筛选、光标回到首项并显示本地化状态提示（含曲目数）；不超过 1 首曲目时 SHALL 为静默 no-op。反转 SHALL 支持 5 秒内通过 `playlist.undo`（`u`）恢复反转前顺序与光标；撤销窗口过期或歌单顺序在反转后被修改时 SHALL 提示过期且不修改歌单。

#### Scenario: 反转歌单曲目

- **WHEN** 歌单 Road 含 [a, b, c]，用户在歌单曲目层级按 `V`
- **THEN** 歌单顺序变为 [c, b, a] 并持久化，状态提示 `Reversed 3 tracks`（中文 `已反转 3 首曲目`）

#### Scenario: 撤销反转

- **WHEN** 反转后 5 秒内用户按 `u`
- **THEN** 歌单顺序恢复为 [a, b, c] 并写回持久化歌单

### Requirement: 歌单列表反转

歌单列表层的 `playlist.list_reverse`（`V`）SHALL 把收藏之外的全部歌单在列表中的顺序反转并立即持久化，内置收藏歌单 SHALL 固定在首位；光标 SHALL 跟随反转前选中的歌单（选中收藏时保持在收藏），过滤生效时 SHALL 按反转后的顺序重算过滤结果且作用于真实歌单；状态栏 SHALL 显示含反转歌单数的本地化瞬态提示。收藏之外的歌单不超过 1 个时 SHALL 为静默 no-op（不改变顺序、不覆盖既有撤销快照、不显示提示）。反转 SHALL 纳入 5 秒撤销窗口（`playlist.undo_delete`），撤销恢复反转前的完整顺序并把光标定位到反转前选中的歌单；窗口过期或列表在反转后被修改时 SHALL 提示已过期且不改变顺序。

#### Scenario: 反转歌单列表

- **WHEN** 歌单列表为 Favorites、A、B、C，用户在歌单列表层选中 B 按 `V`
- **THEN** 顺序变为 Favorites、C、B、A 并持久化，光标仍停留在 B，状态提示 `Reversed 3 playlists`（中文 `已反转 3 个歌单`）

#### Scenario: 撤销反转

- **WHEN** 反转后 5 秒内用户按 `u`
- **THEN** 顺序恢复为 Favorites、A、B、C 并持久化，光标停在反转前选中的歌单

#### Scenario: 收藏固定与 no-op

- **WHEN** 歌单列表为 Favorites、A、B，用户选中收藏按 `V`，或收藏之外只有 1 个歌单时按 `V`
- **THEN** 选中收藏时 Favorites 仍在首位且其余顺序反转为 B、A；仅 1 个非收藏歌单时列表、撤销快照与状态消息均不变

### Requirement: 歌单列表排序

歌单列表层（歌单列表层作用域）的 `playlist.list_sort`（`o`）SHALL 按字段循环排序收藏之外的歌单并立即持久化：`name`（不区分大小写升序）→ `tracks`（曲目数降序）→ `duration`（总时长降序）→ `added`（创建时间升序，零时间最后）→ `missing`（缺失曲目数降序）→ 回到 `name`，排序稳定；内置收藏歌单固定在首位；光标 SHALL 跟随排序前选中的歌单，过滤生效时 SHALL 重算过滤结果并作用于真实歌单；状态栏 SHALL 显示 `Sort: <字段名>` 本地化提示。非收藏歌单不超过 1 个时 SHALL 为静默 no-op（不改变顺序、不覆盖既有撤销快照、不显示提示）。排序 SHALL 纳入 5 秒撤销窗口（`playlist.undo_delete`），撤销恢复排序前的完整顺序并把光标定位到排序前选中的歌单；窗口过期或列表在排序后被修改时 SHALL 提示已过期且不改变顺序。

#### Scenario: 按名称排序

- **WHEN** 歌单列表为 Favorites、Charlie、Alpha、Bravo，用户在歌单列表层选中 Charlie 按 `o`
- **THEN** 顺序变为 Favorites、Alpha、Bravo、Charlie 并持久化，光标停在 Charlie，状态提示 `Sort: Name`（中文 `排序：名称`）

#### Scenario: 循环字段与撤销

- **WHEN** 用户再按 `o` 两次（`tracks` → `duration`）后 5 秒内按 `u`
- **THEN** 歌单顺序恢复为按 `tracks` 排序后的状态并持久化，光标停在排序前选中的歌单

#### Scenario: 按缺失曲目数排序

- **WHEN** 歌单列表含缺失曲目数不同的多个歌单，用户连续按 `o` 到 `missing` 字段
- **THEN** 非收藏歌单按缺失曲目数从多到少排列并持久化，状态提示 `Sort: Missing`（中文 `排序：缺失`），再按 `O` 反转为从少到多

#### Scenario: 仅一个非收藏歌单为空操作

- **WHEN** 收藏之外只有 1 个歌单时用户按 `o`
- **THEN** 列表、撤销快照与状态消息均不变

### Requirement: 重复曲目报告收藏标记

重复曲目报告浮层在收藏集合已加载时 SHALL 在最佳成员已收藏的组行首显示与队列 / 最近播放 / 最常播放浮层相同的收藏心形标记，且行宽计算 SHALL 为该标记预留两列；未收藏或收藏集合未加载时 SHALL NOT 显示标记。

#### Scenario: 已收藏最佳成员显示心形

- **WHEN** 收藏集合已加载且某重复组的最佳成员曲目已收藏，用户打开重复曲目报告浮层
- **THEN** 该组行首显示填充心形标记，`L` 切换收藏后标记即时更新

### Requirement: 歌单曲目列表导出 M3U

歌单曲目列表触发 `library.export_m3u` SHALL 把当前显示的曲目（遵守搜索过滤与显示顺序）写出为扩展 M3U 文件到 `<数据目录>/exports/<歌单名>.m3u`（收藏歌单映射为 `Favorites`，文件名经安全化处理），状态栏显示 `Exported to <路径>`；空列表写出仅含 `#EXTM3U` 头的文件。导出 SHALL NOT 修改歌单或播放队列。

#### Scenario: 导出过滤后的歌单曲目

- **WHEN** 歌单 Road 含三首曲目，用户在其曲目列表搜索过滤出两首后按 `w`
- **THEN** 写出 `<数据目录>/exports/Road.m3u`，按显示顺序只包含这两首曲目，状态栏显示导出路径

### Requirement: 清空歌单曲目与撤销

歌单曲目层级 SHALL 提供动作 `playlist.clear_tracks` 绑定按键 `C`：触发时清空当前歌单的全部曲目（歌单本身保留），刷新曲目列表与计数，状态栏显示 `Cleared <N> tracks from <歌单名>`（中文为 `已清空 <歌单名> 的 <N> 首曲目`），并记录 5 秒撤销快照；空歌单或没有打开的曲目时 `C` SHALL NOT 产生提示或快照。在快照未过期且当前歌单仍为空时按 `u`（`playlist.undo`）SHALL 按原顺序恢复全部曲目并在状态栏提示恢复成功；快照过期或歌单已被修改时撤销 SHALL 提示 `undo_expired` 且不改动歌单。撤销恢复 SHALL 只保留仍在曲库中的曲目并写回持久化歌单。

#### Scenario: 清空歌单后撤销

- **WHEN** 用户打开含 A、B、C 三首曲目的歌单并在曲目层级按 `C`
- **THEN** 歌单曲目列表变空且计数为 0，状态栏显示 `Cleared 3 tracks from <歌单名>`
- **AND** 5 秒内按 `u` 后歌单恢复为 A、B、C 且顺序不变

#### Scenario: 撤销过期或歌单已变更

- **WHEN** 清空后超过 5 秒再按 `u`，或清空后向歌单添加了其他曲目再按 `u`
- **THEN** 状态栏提示撤销已过期且歌单保持当前内容

#### Scenario: 空歌单按 C

- **WHEN** 用户打开空歌单并在曲目层级按 `C`
- **THEN** 不显示清空提示也不记录撤销快照

### Requirement: 移除光标及之后的曲目与撤销

歌单曲目层级 SHALL 提供动作 `playlist.remove_below` 绑定按键 `X`：触发时移除当前光标曲目之后（不含光标曲目，按歌单顺序直至末尾）的全部曲目，光标保持在原曲目上，歌单计数随之刷新，状态栏显示 `Removed <N> tracks from <歌单名>`（中文为 `已从 <歌单名> 移除 <N> 首曲目`），并记录 5 秒撤销快照；空歌单或无有效选中项时 `X` SHALL 无操作。在作用域过滤（搜索）激活时 SHALL 按当前光标对应曲目在完整歌单中的真实位置截断。快照未过期且当前歌单曲目序列仍等于截断后序列时按 `u`（`playlist.undo`）SHALL 按原顺序恢复全部被移除曲目、光标回到原位置并提示恢复成功；快照过期或歌单已被修改时撤销 SHALL 提示 `undo_expired` 且不改动歌单。

#### Scenario: 从光标位置截断并撤销

- **WHEN** 歌单含 A、B、C、D 四首曲目，光标在 B 上按 `X`
- **THEN** 歌单只剩 A、B（移除 2 首），状态栏显示 `Removed 2 tracks from <歌单名>`
- **AND** 5 秒内按 `u` 后歌单恢复为 A、B、C、D 且光标回到 B

#### Scenario: 过滤态下按真实位置截断

- **WHEN** 歌单搜索过滤后光标指向完整歌单中第 3 首曲目时按 `X`
- **THEN** 移除完整歌单中第 3 首之后的全部曲目并清除过滤

#### Scenario: 撤销失效与空操作

- **WHEN** 截断后超过 5 秒再按 `u`，或截断后又向歌单添加了曲目再按 `u`
- **THEN** 状态栏提示撤销已过期且歌单保持当前内容
- **WHEN** 歌单为空时按 `X`
- **THEN** 不显示提示也不记录撤销快照

### Requirement: 在指定位置插入歌单曲目

存储层 SHALL 提供 `InsertTrackAtPosition(playlistID, trackID, position)`：曲目不在歌单中时把它插入到 `position`（0 起始，夹紧到 `[0, 当前曲目数]`，越界视为末尾），原有位于该位置及之后的曲目顺序后移一位并保持位置连续；曲目已在歌单中时 SHALL 不移动、不重复并返回 false。歌单曲目增删与移动的既有行为不受影响。

#### Scenario: 插入到歌单开头与中间

- **WHEN** 歌单为 A、B、C，依次调用 `InsertTrackAtPosition(pl, D, 0)` 与 `InsertTrackAtPosition(pl, E, 2)`
- **THEN** 歌单顺序为 D、A、E、B、C

#### Scenario: 已存在与越界位置

- **WHEN** 对已包含 B 的歌单调用 `InsertTrackAtPosition(pl, B, 0)`，或对 `position = 99` 插入新曲目
- **THEN** 前者不改变顺序并返回 false
- **AND** 后者把曲目追加到歌单末尾

### Requirement: 歌单列表整单切换收藏

在歌单列表层选中歌单触发 `library.like`（`L`）SHALL 对当前歌单全部曲库曲目执行整单收藏切换：若歌单中任一曲目已收藏，则移除其中全部已收藏曲目并显示 `Unfavorited N tracks` / `已取消收藏 N 首曲目`；否则把歌单全部曲目加入收藏并显示 `Favorited N tracks` / `已收藏 N 首曲目`。只统计成员变化数量，切换后歌单列表的曲目数与收藏心形标记 SHALL 刷新，且不改变歌单自身曲目顺序；空歌单按 `L` 无操作。歌单曲目层的 `L` SHALL 保持单曲收藏语义不变。

#### Scenario: 整单加入收藏

- **WHEN** 歌单 Road 含 2 首曲目且均未收藏，用户在歌单列表层选中 Road 按 `L`
- **THEN** 两首曲目加入收藏歌单并显示 `Favorited 2 tracks`

#### Scenario: 已有收藏时整单移除

- **WHEN** Road 含 2 首曲目且其中 1 首已收藏，用户在歌单列表层对 Road 按 `L`
- **THEN** 仅移除那 1 首已收藏曲目并显示 `Unfavorited 1 tracks`

#### Scenario: 空歌单无操作

- **WHEN** 选中的歌单没有曲目，用户按 `L`
- **THEN** 收藏集合保持不变且不报错

### Requirement: 歌单列表缺失行提示与清理

歌单列表每行在曲目数与总时长之后 SHALL 追加本地化缺失提示后缀（英文 ` · N missing`，中文 ` · N 缺失`，N 为 `playlist_tracks` 中已不在曲库的行数；N 为 0 时不显示）。在歌单列表层触发 `playlist.remove_missing`（`X`）SHALL 删除当前歌单的全部缺失行、保持有效曲目原有顺序，并刷新列表；删除数量大于 0 时显示 `Removed N missing tracks from <名称>` / `已从 <名称> 移除 N 条缺失曲目`，为 0 时显示 `No missing tracks` / `没有缺失曲目`。

#### Scenario: 显示缺失数量

- **WHEN** 歌单 Road 含 2 首有效曲目和 1 条已不在曲库的缺失行
- **THEN** 歌单列表 Road 行的曲目数与时长之后显示 ` · 1 missing`

#### Scenario: 清理缺失行

- **WHEN** 用户在歌单列表层选中 Road 按 `X`
- **THEN** 缺失行被删除，有效曲目顺序不变，状态栏显示 `Removed 1 missing tracks from Road`

#### Scenario: 没有缺失行

- **WHEN** 歌单没有缺失行，用户在歌单列表层按 `X`
- **THEN** 歌单内容不变，状态栏显示 `No missing tracks`

### Requirement: 添加到歌单浮层搜索

「添加到歌单」浮层 SHALL 支持 `/`（`library.search`）打开浮层内搜索输入，按统一搜索语义（大小写不敏感、空白分隔 AND、引号短语、已知字段前缀按名称子串匹配、`-` 排除）实时过滤浮层内歌单行；过滤 SHALL 只隐藏不匹配的歌单，SHALL NOT 修改歌单数据或选中目标。过滤态下导航动作 SHALL 移动显示行光标，确认动作 SHALL 作用于显示光标对应的真实歌单并与新建流程互不干扰。输入态 `Enter` SHALL 确认当前显示歌单并关闭浮层，`Esc` SHALL 取消输入并清除浮层查询；输入关闭且过滤生效时 `Esc` SHALL 先清除过滤，再次按 `Esc` 关闭浮层。过滤生效且输入关闭时浮层标题 SHALL 显示查询词与 `library.clear_filter` 键位提示；无匹配时 SHALL 显示包含查询词的本地化空态与清除提示。歌单列表刷新后过滤结果 SHALL 按最新列表重算并夹紧光标；关闭浮层 SHALL 清除过滤状态。

#### Scenario: 过滤并选择歌单

- **WHEN** 「添加到歌单」浮层包含 Night Drive 与 Morning Mix 且用户按 `/` 输入 `night` 后按 `Enter`
- **THEN** 浮层只显示 Night Drive，且当前曲目被加入 Night Drive

#### Scenario: 清除过滤与关闭

- **WHEN** 浮层过滤生效且输入关闭时用户按 `Esc`，随后再次按 `Esc`
- **THEN** 第一次清除过滤并恢复全部歌单，第二次关闭浮层且不修改歌单

#### Scenario: 无匹配歌单

- **WHEN** 用户在浮层搜索一个不匹配任何歌单的名称
- **THEN** 浮层显示包含查询词的空态与清除提示

### Requirement: 歌单列表倒序排序

歌单列表层的 `playlist.list_sort_desc`（`O`）SHALL 反转当前排序字段的比较方向并重排收藏之外的歌单：未选过排序字段时按 `name` 倒序排序，此后在正序与倒序间切换。倒序时顺用于名称（不区分大小写）、曲目数、总时长与创建时间；零时间仍排最后，排序稳定且内置收藏固定首位。倒序排序 SHALL 立即持久化，光标 SHALL 跟随排序前的歌单，过滤结果 SHALL 重算，状态栏 SHALL 显示带 `↓` 标记的本地化提示，并 SHALL 纳入 5 秒撤销窗口；非收藏歌单不超过 1 个时 SHALL 为静默 no-op。

#### Scenario: 歌单列表倒序排序

- **WHEN** 歌单列表为 Favorites、Charlie、Alpha、Bravo，用户在歌单列表层按 `O`
- **THEN** 非收藏歌单按名称倒序排列为 Charlie、Bravo、Alpha（Favorites 仍在首位）并持久化，状态提示 `Sort: Name ↓`
- **AND** 再按 `O` 恢复为 Alpha、Bravo、Charlie

#### Scenario: 倒序当前字段

- **WHEN** 用户先按 `o` 按 `tracks` 排序后按 `O`
- **THEN** 非收藏歌单按曲目数从少到多排列，光标停在同一歌单，5 秒内按 `u` 可撤销

### Requirement: 歌单曲目按播放次数排序

歌单曲目层排序字段为播放次数时，曲目 SHALL 按累计播放次数从多到少排列并持久化，从未播放的曲目排在最后，次数相同回退默认艺术家/专辑顺序；`playlist.sort_desc` 倒序时已播放曲目按次数从少到多排列、从未播放曲目仍排在最后。切换到播放次数排序时 SHALL 异步加载累计播放次数；加载完成前使用当前已缓存的计数快照，不自动改写歌单顺序。清除或移除累计统计后缓存的计数 SHALL 失效。

#### Scenario: 歌单按播放次数排序

- **WHEN** 歌单含播放 3 次的 A 与从未播放的 B，用户在歌单曲目层切换到播放次数排序
- **THEN** 歌单曲目重排为 A、B 并持久化，5 秒内按 `u` 可撤销

#### Scenario: 歌单播放次数倒序

- **WHEN** 歌单处于播放次数排序且用户触发 `playlist.sort_desc`
- **THEN** 已播放曲目按次数从少到多排列，从未播放曲目仍在最后

### Requirement: 添加到歌单浮层排序与反转

「添加到歌单」浮层按 `o` 循环排序字段（与歌单列表相同：手动 → 名称 → 曲目数
→ 总时长 → 添加时间 → 缺失曲目数）、`O` 切换倒序、`V` 反转显示顺序；排序
仅影响浮层显示，每次打开重置为手动顺序，不写回数据库也不改变歌单列表真实
顺序；`/` 过滤后再排序，光标尽量停留在原歌单；非手动排序时标题显示排序
标签。系统 MUST 按上述规则执行。

#### Scenario: 浮层内按名称排序
- **WHEN** 在添加到歌单浮层按 `o` 切到名称排序
- **THEN** 浮层中的歌单按名称排序显示，歌单列表实际顺序不变

#### Scenario: 关闭重开恢复手动顺序
- **WHEN** 排序后关闭浮层再次打开
- **THEN** 浮层恢复为歌单列表的手动顺序

#### Scenario: 过滤后再排序
- **WHEN** 浮层输入 `/` 过滤后按 `o`
- **THEN** 只对匹配的歌单排序并保留过滤

#### Scenario: 浮层按缺失曲目数排序
- **WHEN** 在添加到歌单浮层连续按 `o` 到缺失曲目数字段
- **THEN** 浮层中的歌单按缺失曲目数从多到少显示，歌单列表实际顺序不变

### Requirement: 歌单列表复制歌单名称

歌单列表层级中按 `Ctrl+Y`（`playlist.copy_name`）SHALL 通过 OSC 52 把当前
选中歌单的名称（收藏歌单为 `Favorites`）写入终端剪贴板，状态栏显示
`已复制歌单：<名称>`（英文 `Copied playlist: <名称>`）；写入失败时 SHALL 显示
复制失败提示。原有 `y` 复制歌单（duplicate）行为 MUST 保持不变。

#### Scenario: 复制选中歌单名称
- **WHEN** 歌单列表光标位于名为 `Jazz` 的歌单上并按 `Ctrl+Y`
- **THEN** 终端剪贴板收到 `Jazz` 且状态栏显示 `已复制歌单：Jazz`

### Requirement: CLI 搜索匹配曲目插入队首

CLI SHALL 提供 `--search-queue-next <查询>`：按共享搜索语义匹配曲库曲目
（支持 `--sort-by`、`--sort-desc`、`--limit`），把结果按顺序插入持久化队列
头部并跳过已入队 ID，打印 `Queued N tracks next`；支持 `--dry-run` 仅打印
`Would queue N tracks next`；与其他模式组合 MUST 以退出码 2 退出。

#### Scenario: 插入队首
- **WHEN** 队列为 `[B]` 且用户运行 `--search-queue-next A`
- **THEN** 队列变为 `[A, B]` 且打印 `Queued 1 tracks next`

### Requirement: 歌单排序偏好持久化

歌单曲目层与歌单列表的排序字段与方向偏好 SHALL 持久化到设置键
`playlist_sort_order` / `playlist_sort_desc` 与 `playlist_list_sort` /
`playlist_list_sort_desc`（每次 `o` / `O` 改变时写入），并在应用重启后恢复
为下一次循环与倒序切换的起点；缺失或未知值 SHALL 回退到默认（歌单曲目层为
艺术家/专辑正序，歌单列表为未选择字段）。歌单列表排序字段取值
`default` / `name` / `tracks` / `duration` / `added` / `missing`。恢复的偏好
SHALL NOT 自动改写歌单或歌单曲目的实际顺序，只有用户显式触发排序动作才会
持久化新顺序。

#### Scenario: 歌单曲目层排序偏好重启后生效

- **WHEN** 用户在歌单曲目层按 `o` 切到标题排序后退出并重启，再打开该歌单曲目层
- **THEN** 再次按 `o` 直接切到专辑排序而不是重新从艺术家/专辑开始

#### Scenario: 歌单列表排序偏好重启后生效

- **WHEN** 用户在歌单列表层按 `o` 切到曲目数排序后退出并重启，再按 `o`
- **THEN** 下一次按 `o` 切到总时长排序

#### Scenario: 缺失曲目数排序偏好重启后生效

- **WHEN** 歌单列表停在缺失曲目数排序后退出并重启，再按 `o`
- **THEN** 下一次按 `o` 回到名称排序

#### Scenario: 非法值回退

- **WHEN** `playlist_list_sort` 保存了未知字符串
- **THEN** 重启后歌单列表从默认（未选择字段）开始循环
