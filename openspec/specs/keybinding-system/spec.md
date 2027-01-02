# keybinding-system Specification

## Purpose
定义集中式键位注册表、上下文栈解析与四层键位提示的稳定行为，使物理键只在注册表定义一次，所有页面显示的键位、顺序与文案都由同一来源生成，避免实现、文档与规格之间发生漂移。

## Requirements

### Requirement: 键位注册表单一来源

物理键与 ActionID 的对应关系 SHALL 只在键位注册表中定义。按键分发、状态栏、浮层 footer、帮助浮层与 README SHALL 全部从注册表派生，SHALL NOT 各自硬编码键名。

#### Scenario: 改一处同步生效

- **WHEN** 注册表中某个 ActionID 的绑定键被修改并重新运行生成
- **THEN** 分发、状态栏、footer、帮助浮层与 README 同时显示新键
- **AND** 没有位置仍显示旧键

#### Scenario: 无硬编码键名

- **WHEN** 扫描渲染与提示代码
- **THEN** 不出现键名字符串字面量
- **AND** 所有 chip 由注册表生成

### Requirement: 最终键位映射

注册表 SHALL 把下列 ActionID 绑定到所列物理键：`library.view_tracks` / `library.view_albums` / `library.view_artists` → `1` / `2` / `3`；`queue.open` → `4`；`library.top_played` → `6`；`queue.append` → `e`；`queue.insert_next` → `E`；`queue.move_down` / `queue.move_up` → `J` / `K`；`queue.play_selected` → `Enter`；`playlist.new` → `N`；`playlist.rename` → `F2`；`playback.next` → `n`；`lyrics.offset_earlier` / `lyrics.offset_later` → `[` / `]` 与 `,` / `.`。

#### Scenario: 新键生效

- **WHEN** 用户在曲目列表按 `4`
- **THEN** 队列面板打开
- **AND** 按 `Q` 无任何效果

#### Scenario: 最常播放键

- **WHEN** 用户按 `6`
- **THEN** 解析为 `library.top_played` 并打开最常播放浮层

#### Scenario: 入队键区分

- **WHEN** 用户选中曲目分别按 `e` 与 `E`
- **THEN** `e` 追加到队尾
- **AND** `E` 插到下一首播放

#### Scenario: 队列移动键

- **WHEN** 用户在队列浮层分别按 `J` 与 `K`
- **THEN** 分别触发 `queue.move_down` 与 `queue.move_up`
- **AND** 浮层保持打开

#### Scenario: 队列播放键

- **WHEN** 队列浮层打开且用户按 `Enter`
- **THEN** 触发 `queue.play_selected`
- **AND** 浮层关闭

#### Scenario: 新建键不与下一曲冲突

- **WHEN** 用户在歌单列表层按 `N`
- **THEN** 进入新建歌单流程
- **AND** 按 `n` 触发下一曲而不新建歌单

### Requirement: 上下文栈解析

按键 SHALL 按 `input > confirm > overlay > fullscreen > settings > group > tracklist > global` 优先级由栈顶向下解析，首个绑定该键的 scope SHALL 消费该键。文本输入 scope SHALL NOT 接收单键动作或媒体 F 键；浮层 SHALL 为模态。

#### Scenario: 全屏帮助可关闭

- **WHEN** 用户在全屏视图按 `?`
- **THEN** 帮助浮层显示在当前视图之上
- **AND** 按 `Esc` 只关闭帮助浮层，全屏视图保持

#### Scenario: 输入框字符不被劫持

- **WHEN** 用户在歌单命名框或添加曲目搜索框输入 `q`、`j`、`k`
- **THEN** 字符写入输入框
- **AND** 不触发退出或导航动作

#### Scenario: 浮层模态

- **WHEN** 队列浮层打开且用户按 `n`
- **THEN** 不触发下一曲
- **AND** 队列浮层保持打开

### Requirement: 冲突检测

应用启动 SHALL 校验注册表：同一 scope 内一个物理键 SHALL 只属于一个 ActionID；禁用组合 SHALL NOT 出现在注册表；每个 ActionID SHALL 有中英描述。禁用组合指 `Alt+*`、`Ctrl+Shift+字母`、`Ctrl+I` / `Ctrl+M` / `Ctrl+[` / `Ctrl+Space` / `Ctrl+S` / `Ctrl+Q` / `Ctrl+Z`。`Ctrl+C` SHALL 作为立即退出绑定保留，因为应用在 raw mode 下自行处理中断。校验失败 SHALL 阻止启动并报告具体冲突。

#### Scenario: 重复键阻止启动

- **WHEN** 注册表把同一 scope 的 `e` 同时绑定到两个 ActionID
- **THEN** 应用启动失败
- **AND** 错误指出冲突的 scope、键与两个 ActionID

#### Scenario: 文案缺失阻止启动

- **WHEN** 某 ActionID 缺少中文或英文描述
- **THEN** 应用启动失败
- **AND** 错误指出缺失的 ActionID 与语言

### Requirement: 四层键位提示

状态栏 SHALL 最多显示 6 个 chip，按 `?`、主操作、导航、播放、上下文动作、退出六槽固定排列；窄终端 SHALL 按上下文动作、播放、导航的顺序丢弃，`?`、主操作与退出 SHALL 始终保留。浮层 footer SHALL 显示 2-4 个 chip 且 `Esc` 永远最后；队列浮层非空时 footer SHALL 依次为播放选中、移动、移除与关闭（单项队列省略移动，空队列仅关闭）。帮助浮层 SHALL 分五区，当前上下文区置首。README SHALL 由注册表生成。

#### Scenario: 窄终端丢弃顺序

- **WHEN** 终端宽度不足以显示全部 6 个 chip
- **THEN** 先丢弃上下文动作 chip，再丢弃播放 chip，最后丢弃导航 chip
- **AND** `?`、主操作与退出 chip 保持可见

#### Scenario: 队列浮层 footer 槽位

- **WHEN** 队列浮层打开且队列至少有 2 项
- **THEN** footer 最多显示 4 个 chip：播放选中、移动、移除与关闭
- **AND** 关闭（Esc）位于最后

#### Scenario: 页面不显示未绑定键

- **WHEN** 用户在歌单列表层查看状态栏
- **THEN** 状态栏只显示该页面 scope 栈中可解析的键
- **AND** 不显示当前页面未绑定的键

#### Scenario: 帮助浮层分区展示

- **WHEN** 用户在歌单列表层打开帮助浮层
- **THEN** 当前上下文区只显示该页面的绑定
- **AND** 全局、曲库、歌单、媒体键分区分别展示各自 scope 的绑定

#### Scenario: 帮助浮层分区

- **WHEN** 用户打开帮助浮层
- **THEN** 五个分区按当前上下文、全局、曲库、歌单、媒体键排列
- **AND** 当前上下文区显示当前 scope 的全部绑定

#### Scenario: README 生成块一致

- **WHEN** 运行键位文档生成命令
- **THEN** README 生成块与注册表内容一致
- **AND** 生成块之外的段落不残留旧键

### Requirement: 固定分组顺序

所有键位提示 SHALL 按「退出/取消 → 主操作 → 导航 → 播放 → 当前对象 → 视图/面板 → 系统」分组排列；组内按 `ShortRank` 降序、ActionID 升序排列。同一 scope 的两次渲染 SHALL 产生相同顺序。

#### Scenario: 顺序稳定

- **WHEN** 同一 scope 连续渲染两次键位提示
- **THEN** 两次 chip 顺序完全一致

#### Scenario: 共享键位置一致

- **WHEN** 用户在曲库与歌单曲目层之间切换
- **THEN** `?`、主操作与退出 chip 保持在相同槽位
- **AND** 只有上下文动作槽随 scope 变化

#### Scenario: 队列浮层翻页绑定

- **WHEN** 队列浮层 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 分组视图翻页绑定

- **WHEN** 分组视图 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 歌单列表翻页绑定

- **WHEN** 歌单列表 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`

#### Scenario: 添加到歌单浮层导航绑定

- **WHEN** 「添加到歌单」浮层 scope 解析 `nav.page_down` / `nav.page_up` 或 `nav.top` / `nav.bottom`
- **THEN** 翻页键分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`
- **AND** 首尾键匹配 `g` 与 `G`

#### Scenario: 帮助与信息浮层翻页绑定

- **WHEN** 帮助浮层或信息浮层 scope 解析 `nav.page_down` / `nav.page_up`
- **THEN** 分别匹配 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U`
- **AND** 触发后浮层正文向下或向上滚动一个实际可见正文高度（按该浮层实际 hint 行数计算，不跳行）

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

### Requirement: 相对动作分别描述

成对的相对动作 SHALL 各有独立描述，SHALL NOT 共用「A / B」合并文案。成对动作包括 `n`/`p`、`<`/`>`、`+`/`-`、`r`/`R`、`[`/`]`、`g`/`G`、`e`/`E`、`J`/`K`、F6/F9、F11/F12、歌词浏览的 `↑`/`↓`。

#### Scenario: 下一首与上一首描述不同

- **WHEN** 用户查看帮助浮层的 `n` 与 `p` 行
- **THEN** `n` 显示下一首描述
- **AND** `p` 显示上一首描述且与 `n` 不相同

#### Scenario: 快退与歌词偏移描述不同

- **WHEN** 用户查看 `<`、`>`、`[`、`]` 的描述
- **THEN** 四个描述两两不同
- **AND** `[`、`]` 的描述包含歌词时间轴语义

### Requirement: 状态栏 chip 标签对应动作

状态栏 chip 标签 SHALL 描述该 chip 触发的动作。`j/k` SHALL 标注为下/上一首，全屏 `↑/↓` SHALL 标注为浏览歌词，`< >` SHALL 标注为快退/进，`[ ]` SHALL 标注为歌词偏移；`< >` 与 `[ ]` SHALL NOT 使用相同标签。

#### Scenario: 导航与播放标签区分

- **WHEN** 用户在曲目列表查看状态栏
- **THEN** `j/k` chip 不显示下一首
- **AND** `n/p` chip 显示下一首/上一首

#### Scenario: 全屏滚动标签

- **WHEN** 用户在全屏歌词视图查看状态栏
- **THEN** `↑/↓` chip 显示浏览歌词
- **AND** 不显示下一首

### Requirement: 内联输入 footer 位置一致

曲库搜索与歌单添加曲目两个内联输入面板的 footer SHALL 都显示在输入行的紧邻下一行，SHALL NOT 出现在结果区底部。

#### Scenario: 两个输入面板 footer 对齐

- **WHEN** 用户分别打开曲库搜索与添加曲目面板
- **THEN** 两处 `Enter` / `Esc` chip 都紧跟输入行
- **AND** 都位于结果行之前

### Requirement: 空态多行文案逐行居中

空态多行文案 SHALL 每行独立居中；SHALL NOT 因按最宽行左对齐而让较短行偏移。

#### Scenario: 中文空态居中

- **WHEN** 中文界面显示歌单空态「暂无曲目」与动作 chip 两行
- **THEN** 每行左右留白相等
- **AND** 短行不与长行共用同一左边界

### Requirement: 分组视图折叠播放状态

右栏折叠且有播放曲目时，分组视图 SHALL 在头部右侧显示与曲目视图一致的压缩播放状态。

#### Scenario: 专辑视图折叠

- **WHEN** 用户折叠右栏并停留在专辑视图
- **THEN** 头部右侧显示播放状态
- **AND** 与曲目视图使用同一 `buildCollapsedPlayStatus` 结果

### Requirement: 分组视图不继承曲目层动作

Albums / Artists 分组视图 SHALL NOT 把仅属于曲目列表的 ActionID 加入自己的 scope 栈；`a`、`e`、`E` SHALL NOT 在该视图解析到动作，避免作用于隐藏的平铺光标；只读的 `library.track_info`（`i`）SHALL 可在分组视图解析并作用于当前选中的分组；`library.search`（`/`）SHALL 可在分组视图解析并发起曲库搜索。

#### Scenario: 分组视图按键无副作用

- **WHEN** 用户在专辑视图按 `e`
- **THEN** 队列内容不变
- **AND** 该键不出现在当前上下文的键位提示中

#### Scenario: 收藏仍作用于选中分组

- **WHEN** 用户在专辑视图选中第二个专辑并触发 `library.like`
- **THEN** 收藏状态作用于该专辑的曲目
- **AND** 不作用于平铺列表中隐藏光标的曲目

#### Scenario: 分组视图查看分组曲目信息

- **WHEN** 用户在 Albums 或 Artists 分组视图选中一个分组并触发 `library.track_info`
- **THEN** 曲目信息浮层展示该分组第一首曲目的元数据
- **AND** 该键出现在分组视图的帮助浮层与 README 分组表中

#### Scenario: 分组视图发起搜索

- **WHEN** 用户在 Albums 或 Artists 分组视图按 `/`
- **THEN** 该键解析为 `library.search` 并打开搜索输入框
- **AND** 该键出现在分组视图的帮助浮层与 README 分组表中

### Requirement: 浮层内帮助保留底层浮层

在非帮助浮层内触发 `global.help` SHALL 打开帮助浮层并记住底层浮层；关闭帮助 SHALL 恢复底层浮层，SHALL NOT 直接回到主视图。

#### Scenario: 加入歌单浮层内查看帮助

- **WHEN** 用户在加入歌单浮层按 `?` 再按 Esc
- **THEN** 回到加入歌单浮层
- **AND** 浮层内容保持不变

### Requirement: 状态栏不超出终端宽度

状态栏 SHALL 按当前 pinned chip 的实际宽度预留状态消息空间；超宽状态消息 SHALL 截断并以单个省略号结尾；任何终端宽度下渲染结果 SHALL NOT 超过终端宽度。

#### Scenario: 长状态消息

- **WHEN** 终端宽度足以保留 pinned chip 但不足以显示完整状态消息（如宽度为 80）
- **THEN** 状态消息被截断并以单个省略号结尾
- **AND** 状态栏可见宽度不超过 40 列

### Requirement: 帮助浮层展示共享列表键

帮助浮层 SHALL 展示仅绑定在 `tracklist` scope 的键（PageUp / PageDown、`e` / `E`、歌词偏移 `[` / `]`），与 README 生成表保持一致。

#### Scenario: 曲目列表帮助

- **WHEN** 用户在曲目列表打开帮助浮层
- **THEN** 能看到 `e` 与 `E` 两行
- **AND** 能看到 PageDown / PageUp 行

### Requirement: 分组下钻显示来源与返回提示

从 Albums / Artists 下钻到曲目列表时，列表头部 SHALL 显示来源分组名与返回提示，SHALL NOT 只显示通用曲库标题。

#### Scenario: 专辑下钻

- **WHEN** 用户在 Albums 视图选中专辑并进入曲目
- **THEN** 头部显示该专辑名
- **AND** 头部显示返回提示

### Requirement: 文本输入光标闪烁消息分派

所有文本输入作用域（曲库搜索、歌单新建/重命名、添加曲目搜索、设置编辑、浮层新建歌单）中，聚焦的输入框 SHALL 在其发出的光标闪烁消息到达 `Update` 时接收该消息并返回下一次闪烁命令，使光标持续闪烁；无活动输入态时该消息 SHALL 被安全忽略。

#### Scenario: 歌单命名输入框持续闪烁

- **WHEN** 用户在歌单列表新建或重命名歌单，输入框聚焦并收到一次 `cursor.BlinkMsg`
- **THEN** `Update` 把消息转发给歌单命名输入框
- **AND** 返回非空的续期命令且光标可见性翻转

#### Scenario: 设置编辑与添加曲目输入框持续闪烁

- **WHEN** 用户在设置面板编辑目录/选项或添加曲目面板输入查询并收到 `cursor.BlinkMsg`
- **THEN** 对应输入框接收该消息并返回续期命令

### Requirement: 输入框聚焦启动光标闪烁

触发 `library.search`、设置面板文本字段进入编辑态、歌单新建/重命名、浮层新建歌单与添加曲目面板时，程序 SHALL 返回聚焦输入框产生的光标闪烁命令，使输入框聚焦后光标立即开始闪烁，SHALL NOT 丢弃该命令或重复投放初始闪烁消息。

#### Scenario: 搜索框聚焦开始闪烁

- **WHEN** 用户触发 `library.search`
- **THEN** 返回的 tea.Cmd 非空
- **AND** 执行后产生光标闪烁消息

#### Scenario: 设置编辑态聚焦开始闪烁

- **WHEN** 用户在设置面板对音乐目录或 p2chip 选项字段触发编辑
- **THEN** 返回的 tea.Cmd 非空
- **AND** 执行后产生光标闪烁消息

### Requirement: 歌单曲目层级搜索绑定

键位注册表 SHALL 在 playlist.tracks 作用域绑定 `library.search` 到 `/`，并在该作用域存在可见过滤时绑定 `library.clear_filter` 到 `Esc`；这些绑定 SHALL 由注册表派生到帮助浮层与 README 键位表。

#### Scenario: 歌单曲目按斜杠搜索

- **WHEN** 用户在歌单曲目层级按 `/`
- **THEN** 触发 `library.search` 并进入搜索输入态

#### Scenario: 歌单曲目清除过滤绑定

- **WHEN** 歌单曲目层级存在生效的搜索过滤时按 `Esc`
- **THEN** 触发 `library.clear_filter` 而非返回歌单列表

### Requirement: 最近播放键位绑定

键位注册表 SHALL 把 `replay.open` 绑定到 `5`（任意主视图可用），把 `replay.close` 绑定到 `Esc` 与 `replay.play_selected` 绑定到 `Enter`（最近播放浮层作用域下），并将浮层作用域纳入导航动作与 `nav.page_down` / `nav.page_up` 的解析范围。

#### Scenario: 按 5 打开最近播放

- **WHEN** 用户在任意主视图按 `5`
- **THEN** 触发 `replay.open` 打开最近播放浮层

#### Scenario: 浮层内按键解析

- **WHEN** 最近播放浮层打开时用户按 `Enter` 或 `Esc`
- **THEN** 分别解析为 `replay.play_selected` 与 `replay.close`
- **AND** `j` / `k` / `g` / `G` / `PgDn` / `PgUp` 按浮层光标移动解析

### Requirement: 最近播放清空键位

键位注册表 SHALL 在最近播放浮层作用域下把 `replay.clear` 绑定到 `C`，且 `C` SHALL NOT 在其他作用域触发清空播放历史；帮助数据（描述文案）与 README 生成表 SHALL 包含该绑定。

#### Scenario: 浮层内按 C 清空

- **WHEN** 最近播放浮层打开且用户按 `C`
- **THEN** 触发 `replay.clear`

#### Scenario: 其他视图按 C 不触发历史清空

- **WHEN** 用户在曲库或歌单视图按 `C`
- **THEN** 不触发 `replay.clear`
- **AND** 播放历史保持不变

### Requirement: 最近播放浮层入队收藏键位

键位注册表 SHALL 在最近播放浮层作用域下解析 `queue.append`、`queue.insert_next` 与 `library.like` 到其既有物理键（`e`、`E`、`L`），并 SHALL NOT 因其他页面遮罩改变这些键在本作用域的解析结果；README 生成表 SHALL 在最近播放分组列出这些键。

#### Scenario: 浮层内按键解析

- **WHEN** 最近播放浮层打开且用户按 `e`、`E` 或 `L`
- **THEN** 分别解析为 `queue.append`、`queue.insert_next` 与 `library.like`
- **AND** 浮层保持打开

### Requirement: 歌单列表层级搜索绑定

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `library.search` 绑定到 `/`；当列表过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 保持既有行为。帮助浮层与 README 生成表 SHALL 列出该绑定。

#### Scenario: 歌单列表按斜杠搜索

- **WHEN** 用户在歌单列表层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 过滤可见时 Esc 清除

- **WHEN** 歌单列表层过滤生效且用户按 `Esc`
- **THEN** 解析为 `library.clear_filter`
- **AND** 过滤清空

#### Scenario: 无过滤时 Esc 不误清

- **WHEN** 歌单列表层无过滤且用户按 `Esc`
- **THEN** 不解析为 `library.clear_filter`

### Requirement: 本地曲库排序键位

键位注册表 SHALL 在本地曲库作用域（曲目列表、专辑/艺术家分组列表与分组视图）把 `library.cycle_sort` 绑定到 `o`；歌单作用域与浮层 SHALL NOT 解析该键位。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 曲目列表按 o 切换排序

- **WHEN** 用户在本地曲库曲目列表按 `o`
- **THEN** 解析为 `library.cycle_sort` 并切换排序方式

#### Scenario: 分组视图按 o 切换排序

- **WHEN** 用户在本地曲库专辑或艺术家分组视图按 `o`
- **THEN** 解析为 `library.cycle_sort` 并切换排序方式

#### Scenario: 歌单作用域不触发排序

- **WHEN** 用户在歌单列表或歌单曲目层按 `o`
- **THEN** 不解析为 `library.cycle_sort`

### Requirement: 队列浮层搜索绑定

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `library.search` 绑定到 `/`；当队列过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 解析为 `queue.close`。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 队列浮层按斜杠搜索

- **WHEN** 用户在队列浮层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 队列过滤可见时 Esc 清除

- **WHEN** 队列过滤生效且输入已关闭时用户按 `Esc`
- **THEN** 解析为 `library.clear_filter` 而非 `queue.close`

#### Scenario: 队列无过滤时 Esc 关闭

- **WHEN** 队列浮层打开且无过滤时用户按 `Esc`
- **THEN** 解析为 `queue.close`

### Requirement: 最近播放浮层搜索绑定

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent）把 `library.search` 绑定到 `/`；当最近播放过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 解析为 `replay.close`。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 最近播放浮层按斜杠搜索

- **WHEN** 用户在最近播放浮层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 过滤可见时 Esc 清除

- **WHEN** 最近播放过滤生效且输入已关闭时用户按 `Esc`
- **THEN** 解析为 `library.clear_filter` 而非 `replay.close`

#### Scenario: 无过滤时 Esc 关闭

- **WHEN** 最近播放浮层打开且无过滤时用户按 `Esc`
- **THEN** 解析为 `replay.close`

### Requirement: 睡眠定时键位

键位注册表 SHALL 在全局作用域把 `playback.sleep_timer` 绑定到 `t`、把 `playback.sleep_cancel` 绑定到 `T`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。文本输入作用域中的 `t` / `T` SHALL 继续作为普通字符写入输入框而不触发睡眠定时动作。

#### Scenario: 全局按 t 设定与 T 取消

- **WHEN** 用户在曲目列表按 `t`，随后按 `T`
- **THEN** 分别解析为 `playback.sleep_timer` 与 `playback.sleep_cancel`
- **AND** 帮助浮层与 README 键位表列出这两个绑定

#### Scenario: 输入框透传

- **WHEN** 用户在搜索输入框输入字符 `t` 或 `T`
- **THEN** 字符写入输入框
- **AND** 睡眠定时状态不变

### Requirement: 歌单列表移动键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_move_down` 绑定到 `J`、把 `playlist.list_move_up` 绑定到 `K`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。曲目列表与队列浮层的既有 `J` / `K` 移动绑定 SHALL 保持各自语义不变。

#### Scenario: 歌单列表按 J/K 移动

- **WHEN** 用户在歌单列表层分别按 `J` 与 `K`
- **THEN** 分别解析为 `playlist.list_move_down` 与 `playlist.list_move_up`
- **AND** 帮助浮层与 README 键位表列出这两个绑定

#### Scenario: 曲目层移动语义不变

- **WHEN** 用户在歌单曲目层级或队列浮层按 `J`
- **THEN** 仍解析为原有的曲目移动动作

### Requirement: 队列清空撤销键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.undo_clear` 绑定到 `u`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `queue.undo_clear` 为队列撤销（歌单曲目层的 `u` 仍为曲目移除撤销）。

#### Scenario: 队列浮层按 u 撤销

- **WHEN** 用户在队列浮层按 `u`
- **THEN** 解析为 `queue.undo_clear`
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 歌单曲目层 u 语义不变

- **WHEN** 用户在歌单曲目层按 `u`
- **THEN** 仍解析为 `playlist.undo`

### Requirement: 歌单列表复制键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.duplicate` 绑定到 `y`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `y` 为歌单复制。

#### Scenario: 歌单列表按 y 复制

- **WHEN** 用户在歌单列表层按 `y`
- **THEN** 解析为 `playlist.duplicate`
- **AND** 帮助浮层与 README 键位表列出该绑定

### Requirement: 队列浮层保存键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.save_playlist` 绑定到 `s`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `s` 为队列保存。

#### Scenario: 队列浮层按 s 保存

- **WHEN** 用户在队列浮层按 `s`
- **THEN** 解析为 `queue.save_playlist`
- **AND** 帮助浮层与 README 键位表列出该绑定

### Requirement: 最近播放移除键位

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent）把 `replay.remove` 绑定到 `x`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。最近播放浮层非空时 footer SHALL 包含播放选中、入队、移除、清空与关闭提示（5 个槽位），空历史时只保留关闭；`library.like`（`L`）仍在该作用域可解析但不占 footer 槽位。

#### Scenario: 最近播放浮层按 x 移除

- **WHEN** 用户在最近播放浮层按 `x`
- **THEN** 解析为 `replay.remove`
- **AND** README 键位表列出该绑定

#### Scenario: footer 槽位顺序

- **WHEN** 最近播放浮层历史非空
- **THEN** footer 依次显示播放选中、入队、移除、清空与关闭
- **AND** `Esc` 位于最后

### Requirement: 歌单随机重排键位

键位注册表 SHALL 在歌单曲目层作用域（playlist.tracks）把 `playlist.shuffle` 绑定到 `S`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲目列表与其他作用域 SHALL NOT 解析 `S` 为歌单重排。

#### Scenario: 歌单曲目层按 S 重排

- **WHEN** 用户在歌单曲目层按 `S`
- **THEN** 解析为 `playlist.shuffle`
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 本地曲目列表不触发重排

- **WHEN** 用户在本地曲目列表按 `S`
- **THEN** 不解析为 `playlist.shuffle`

### Requirement: 歌单排序键位

键位注册表 SHALL 在歌单曲目层级作用域把 `playlist.sort` 绑定到 `o`；本地曲库与歌单列表层级 SHALL NOT 把该键解析为 `playlist.sort`（本地曲库仍解析为 `library.cycle_sort`）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单曲目层级按 o 排序

- **WHEN** 用户在歌单曲目层级按 `o`
- **THEN** 解析为 `playlist.sort` 并切换歌单排序方式

#### Scenario: 本地曲库按 o 仍为曲库排序

- **WHEN** 用户在本地曲库按 `o`
- **THEN** 解析为 `library.cycle_sort`

#### Scenario: 歌单列表层级不触发歌单排序

- **WHEN** 用户在歌单列表层级按 `o`
- **THEN** 不解析为 `playlist.sort`

### Requirement: 歌单列表整单入队键位

键位注册表 SHALL 在歌单列表作用域把 `queue.playlist_append` 绑定到 `I`、把 `queue.playlist_play_next` 绑定到 `H`；本地曲库、歌单曲目层级及其余作用域 SHALL NOT 把 `I`/`H` 解析为这两个动作（曲目层仍解析为 `queue.append`/`queue.insert_next`）。README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 歌单列表按 I 入队

- **WHEN** 用户在歌单列表层按 `I`
- **THEN** 解析为 `queue.playlist_append`

#### Scenario: 歌单列表按 H 下一首播放整单

- **WHEN** 用户在歌单列表层按 `H`
- **THEN** 解析为 `queue.playlist_play_next`

#### Scenario: 曲目层键位不受影响

- **WHEN** 用户在本地曲库或歌单曲目层按 `e` 或 `E`
- **THEN** 解析为 `queue.append` 或 `queue.insert_next`

### Requirement: 歌单列表播放键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.play` 绑定到 `P`；其他作用域 SHALL NOT 把 `P` 解析为 `playlist.play`（`Enter` 仍解析为 `playlist.open` 进入歌单层级）。README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 P 播放整单

- **WHEN** 用户在歌单列表层按 `P`
- **THEN** 解析为 `playlist.play`

#### Scenario: 曲目层按 P 不触发整单播放

- **WHEN** 用户在本地曲库曲目层按 `P`
- **THEN** 不解析为 `playlist.play`

### Requirement: 歌单过滤导出键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.export_filtered` 绑定到 `W`；其他作用域 SHALL NOT 把 `W` 解析为 `playlist.export_filtered`。README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 W 导出

- **WHEN** 用户在歌单列表层按 `W`
- **THEN** 解析为 `playlist.export_filtered`

#### Scenario: 曲目层按 W 不触发导出

- **WHEN** 用户在本地曲库曲目层按 `W`
- **THEN** 不解析为 `playlist.export_filtered`

### Requirement: 歌单列表撤销删除键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.undo_delete` 绑定到 `u`；歌单曲目层级 SHALL NOT 把 `u` 解析为 `playlist.undo_delete`（该层仍解析为 `playlist.undo`）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 u 撤销删除

- **WHEN** 用户在歌单列表层按 `u`
- **THEN** 解析为 `playlist.undo_delete`

#### Scenario: 歌单曲目层按 u 仍为撤销移除

- **WHEN** 用户在歌单曲目层按 `u`
- **THEN** 解析为 `playlist.undo`

### Requirement: 分组视图整组入队与播放键位

键位注册表 SHALL 在分组视图作用域把 `library.queue_group_append` 绑定到 `I`、把 `library.queue_group_play_next` 绑定到 `H`、把 `library.play_group` 绑定到 `P`；本地曲库曲目层与歌单作用域 SHALL NOT 把这些键解析为分组动作（歌单列表仍解析为对应的歌单整单动作）。帮助浮层与 README 生成键位表 SHALL 列出这些绑定。

#### Scenario: 分组视图按 I 整组入队

- **WHEN** 用户在专辑视图按 `I`
- **THEN** 解析为 `library.queue_group_append`

#### Scenario: 分组视图按 P 播放整组

- **WHEN** 用户在艺术家视图按 `P`
- **THEN** 解析为 `library.play_group`

#### Scenario: 歌单列表键位不受影响

- **WHEN** 用户在歌单列表层按 `P`
- **THEN** 解析为 `playlist.play`

### Requirement: 最近播放撤销键位

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent 作用域）把 `replay.undo` 绑定到 `u`；其他作用域 SHALL NOT 把该绑定解析为 `replay.undo`（歌单与队列的 `u` 仍解析为各自的撤销动作）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 最近播放浮层按 u 撤销

- **WHEN** 用户在最近播放浮层按 `u`
- **THEN** 解析为 `replay.undo`

#### Scenario: 队列浮层键位不受影响

- **WHEN** 用户在队列浮层按 `u`
- **THEN** 解析为 `queue.undo_clear`

### Requirement: 最常播放撤销清空键位

键位注册表 SHALL 在最常播放浮层作用域（overlay.top_played）把 `top_played.undo_clear` 绑定到 `u`；其他作用域 SHALL NOT 把该绑定解析为 `top_played.undo_clear`（队列与最近播放浮层的 `u` 仍解析为各自的撤销动作）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 最常播放浮层按 u 撤销

- **WHEN** 用户在最常播放浮层按 `u`
- **THEN** 解析为 `top_played.undo_clear`

#### Scenario: 最近播放浮层键位不受影响

- **WHEN** 用户在最近播放浮层按 `u`
- **THEN** 解析为 `replay.undo`

### Requirement: 队列随机重排键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.shuffle` 绑定到 `S`；歌单曲目层级与本地曲库 SHALL NOT 把 `S` 解析为 `queue.shuffle`（歌单曲目层仍解析为 `playlist.shuffle`）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 队列浮层按 S 重排

- **WHEN** 用户在队列浮层按 `S`
- **THEN** 解析为 `queue.shuffle`

#### Scenario: 歌单曲目层键位不受影响

- **WHEN** 用户在歌单曲目层按 `S`
- **THEN** 解析为 `playlist.shuffle`

### Requirement: 队列排序键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.sort` 绑定到 `o`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库、歌单曲目层与其他作用域 SHALL NOT 把该作用域的 `o` 解析为 `queue.sort`（本地曲库仍解析为 `library.cycle_sort`，歌单曲目层仍解析为 `playlist.sort`）。

#### Scenario: 队列浮层按 o 排序

- **WHEN** 用户在队列浮层按 `o`
- **THEN** 解析为 `queue.sort` 并按当前循环状态排序队列
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 其他作用域 o 语义不变

- **WHEN** 用户在本地曲库或歌单曲目层按 `o`
- **THEN** 仍解析为 `library.cycle_sort` 或 `playlist.sort`

### Requirement: 分组视图整组加入歌单键位

键位注册表 SHALL 在分组视图作用域（group）把 `library.add_group_to_playlist` 绑定到 `a`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库曲目层 SHALL NOT 把 `a` 解析为 `library.add_group_to_playlist`（仍解析为 `library.add_to_playlist`），歌单曲目层 SHALL NOT 解析为它（仍解析为 `playlist.add_track`）。

#### Scenario: 分组视图按 a 整组加入歌单

- **WHEN** 用户在专辑或艺术家分组视图按 `a`
- **THEN** 解析为 `library.add_group_to_playlist` 并打开带整组目标的添加浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 曲目层 a 语义不变

- **WHEN** 用户在本地曲库曲目层或歌单曲目层按 `a`
- **THEN** 仍解析为 `library.add_to_playlist` 或 `playlist.add_track`

### Requirement: 浮层跳到正在播放键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `nav.jump_playing` 绑定到 `c`，与列表视图保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。浮层 footer 的既有槽位不变，`c` 通过帮助浮层与 README 表可发现。

#### Scenario: 队列浮层按 c 跳到正在播放

- **WHEN** 队列浮层打开且用户按 `c`
- **THEN** 解析为 `nav.jump_playing` 并把光标移到正在播放的队列项

#### Scenario: 历史浮层按 c 跳到正在播放

- **WHEN** 最近播放或最常播放浮层打开且用户按 `c`
- **THEN** 解析为 `nav.jump_playing` 并把光标移到当前播放曲目所在行

### Requirement: 浮层加入歌单键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `library.add_to_playlist` 绑定到 `a`，与本地曲库曲目层保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。分组视图的 `a` 仍解析为 `library.add_group_to_playlist`，本地曲库曲目层的 `a` 仍解析为 `library.add_to_playlist`，互不影响。浮层 footer 既有槽位不变。

#### Scenario: 队列浮层按 a 加入歌单

- **WHEN** 队列浮层打开且用户按 `a`
- **THEN** 解析为 `library.add_to_playlist` 并打开带选中队列条目目标的添加浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 历史浮层按 a 加入歌单

- **WHEN** 最近播放或最常播放浮层打开且用户按 `a`
- **THEN** 解析为 `library.add_to_playlist` 并打开以当前选中行为目标的添加浮层

#### Scenario: 其他作用域语义不变

- **WHEN** 用户在分组视图或本地曲库曲目层按 `a`
- **THEN** 分别仍解析为 `library.add_group_to_playlist` 与 `library.add_to_playlist`

### Requirement: 浮层曲目信息键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `library.track_info` 绑定到 `i`，与本地曲库曲目层保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。信息浮层内 `i` 仍解析为关闭动作而不触发 `library.track_info`，帮助浮层内 `i` 不被解析为 `library.track_info`。浮层 footer 既有槽位不变。

#### Scenario: 队列浮层按 i 查看曲目信息

- **WHEN** 队列浮层打开且用户按 `i`
- **THEN** 解析为 `library.track_info` 并打开以选中队列条目为目标的信息浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 历史浮层按 i 查看曲目信息

- **WHEN** 最近播放或最常播放浮层打开且用户按 `i`
- **THEN** 解析为 `library.track_info` 并打开以当前选中行为目标的信息浮层

#### Scenario: 信息浮层内 i 仍为关闭

- **WHEN** 信息浮层打开时用户按 `i`
- **THEN** 解析为关闭动作（`overlay.cancel` 或 `overlay.info_close`）并关闭信息浮层

### Requirement: 队列浮层收藏键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `library.like` 绑定到 `L`，与曲目列表、最近播放与最常播放浮层保持同一物理键；触发时解析为 `library.like` 并作用于队列浮层光标选中条目（缺失条目无操作）。帮助浮层与 README 生成键位表 SHALL 在队列浮层分组列出该绑定；队列 footer 既有槽位不变。

#### Scenario: 队列浮层按 L 收藏

- **WHEN** 队列浮层打开且用户按 `L`
- **THEN** 解析为 `library.like` 并切换选中队列条目的收藏状态

#### Scenario: 帮助与键位表列出绑定

- **WHEN** 打开帮助浮层或查看 README 生成的队列浮层键位表
- **THEN** 列出 `L` 对应 `library.like`

#### Scenario: footer 槽位不变

- **WHEN** 队列浮层打开
- **THEN** footer 槽位保持既有顺序，不新增收藏 chip

### Requirement: 输入框结果首尾跳转

键位注册表 SHALL 在输入作用域 `input.search` 与 `input.add_tracks` 把 `nav.top` 绑定到 `ctrl+g`、把 `nav.bottom` 绑定到 `ctrl+o`，且 SHALL NOT 占用文本输入框默认用于光标或删除编辑的组合键。在任一搜索输入框（曲库、歌单曲目、歌单列表、队列、最近播放、最常播放）或歌单添加曲目面板的结果非空时触发 `nav.top` / `nav.bottom` SHALL 把结果光标移到首行 / 末行并保持选中行可见（搜索框同步滚动文本）；结果为空时 SHALL 无操作。

#### Scenario: 搜索框跳到结果首尾

- **WHEN** 用户在曲库搜索框输入查询得到多行结果，触发 `nav.bottom` 后再触发 `nav.top`
- **THEN** 结果光标先移到末行、再回到首行
- **AND** 查询文本不被修改

#### Scenario: 浮层与歌单搜索框一致

- **WHEN** 用户在队列浮层、最近播放浮层或歌单列表搜索框中触发 `nav.top` / `nav.bottom`
- **THEN** 对应结果光标在过滤后的首行与末行之间跳转

#### Scenario: 添加曲目面板与空结果

- **WHEN** 用户在添加曲目面板触发 `nav.bottom`
- **THEN** 结果光标移到最后一个结果
- **WHEN** 搜索结果为空时触发 `nav.top` 或 `nav.bottom`
- **THEN** 光标保持不变且不报错

### Requirement: 队列去重键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.dedupe` 绑定到 `D`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把 `D` 解析为 `queue.dedupe`。

#### Scenario: 队列浮层按 D

- **WHEN** 队列浮层打开且用户按 `D`
- **THEN** 解析为 `queue.dedupe` 并去除重复队列条目

#### Scenario: 其他作用域

- **WHEN** 本地曲库或歌单曲目层按 `D`
- **THEN** 不解析为 `queue.dedupe`

### Requirement: 歌单去重键位

键位注册表 SHALL 在歌单曲目作用域（playlist.tracks）把 `playlist.dedupe` 绑定到 `D`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含队列浮层、本地曲库、歌单列表）SHALL NOT 把 `D` 解析为 `playlist.dedupe`（队列浮层仍解析为 `queue.dedupe`）。

#### Scenario: 歌单曲目层按 D

- **WHEN** 歌单曲目层且用户按 `D`
- **THEN** 解析为 `playlist.dedupe` 并去除重复歌单曲目

#### Scenario: 队列浮层与本地曲库

- **WHEN** 队列浮层或本地曲库按 `D`
- **THEN** 不解析为 `playlist.dedupe`

### Requirement: 队列与歌单反转键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.reverse` 绑定到 `V`，并在歌单曲目作用域（playlist.tracks）把 `playlist.reverse` 绑定到 `V`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。其他作用域（含本地曲库、歌单列表、最近 / 最常播放浮层）SHALL NOT 把 `V` 解析为这两个动作。

#### Scenario: 队列浮层反转键位

- **WHEN** 队列浮层打开时用户按 `V`
- **THEN** 解析为 `queue.reverse` 并反转队列顺序

#### Scenario: 歌单曲目反转键位

- **WHEN** 歌单曲目层级用户按 `V`
- **THEN** 解析为 `playlist.reverse` 并反转歌单曲目顺序
- **WHEN** 本地曲库或歌单列表层级用户按 `V`
- **THEN** 不解析为 `queue.reverse` 或 `playlist.reverse`

### Requirement: 队列移除缺失条目键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.prune` 绑定到 `X`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含本地曲库、歌单列表、最近 / 最常播放浮层）SHALL NOT 把 `X` 解析为 `queue.prune`。

#### Scenario: 队列浮层清理键位

- **WHEN** 队列浮层打开时用户按 `X`
- **THEN** 解析为 `queue.prune` 并移除队列中不在曲库的条目
- **WHEN** 本地曲库或歌单列表层级用户按 `X`
- **THEN** 不解析为 `queue.prune`

### Requirement: 最常播放移除键位

键位注册表 SHALL 在最常播放浮层作用域（overlay.top_played）把 `top_played.remove` 绑定到 `x`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把该键解析为 `top_played.remove`（队列与最近播放浮层的 `x` 仍解析为各自的移除动作）；最常播放浮层非空时 footer 槽位（5 个）SHALL 保持不变。

#### Scenario: 最常播放浮层按 x 移除

- **WHEN** 用户在最常播放浮层按 `x`
- **THEN** 解析为 `top_played.remove`
- **AND** README 键位表列出该绑定

#### Scenario: 其他浮层键位不受影响

- **WHEN** 用户在队列浮层或最近播放浮层按 `x`
- **THEN** 分别解析为 `queue.remove` 与 `replay.remove`
- **AND** 最常播放浮层非空时 footer 仍为 5 个槽位

### Requirement: 歌单列表反转键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_reverse` 绑定到 `V`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含本地曲库、队列与最近 / 最常播放浮层）SHALL NOT 把 `V` 解析为 `playlist.list_reverse`（队列浮层与歌单曲目层的 `V` 仍解析为各自的反转动作）。

#### Scenario: 歌单列表按 V 反转

- **WHEN** 歌单列表层用户按 `V`
- **THEN** 解析为 `playlist.list_reverse`
- **AND** README 键位表列出该绑定

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在队列浮层或歌单曲目层按 `V`
- **THEN** 分别解析为 `queue.reverse` 与 `playlist.reverse`

### Requirement: 歌单列表排序键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_sort` 绑定到 `o`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把 `o` 解析为 `playlist.list_sort`（本地曲库、队列、最近、最常播放与歌单曲目层的 `o` 仍解析为各自的排序动作）。

#### Scenario: 歌单列表按 o 排序

- **WHEN** 歌单列表层用户按 `o`
- **THEN** 解析为 `playlist.list_sort`
- **AND** README 键位表列出该绑定

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在歌单曲目层或本地曲库按 `o`
- **THEN** 分别解析为 `playlist.sort` 与 `library.cycle_sort`

### Requirement: 浮层曲目 M3U 导出

键位注册表 SHALL 在队列浮层把 `queue.export_m3u` 绑定到 `w`、在最近播放浮层把 `replay.export_m3u` 绑定到 `w`、在最常播放浮层把 `top_played.export_m3u` 绑定到 `w`；其他作用域 SHALL NOT 把这些键解析为对应动作。触发时 SHALL 把当前浮层列表中的曲目按显示顺序写出到 `<数据目录>/exports/<名称>.m3u`（队列跳过已不在曲库的条目，名称为队列默认歌单名 / 最近播放标题 / 最常播放标题），状态栏显示 `Exported to <路径>`；写入失败或无存储时显示 `Export failed: <原因>`。空列表 SHALL 写出仅含 `#EXTM3U` 头的文件。

#### Scenario: 队列导出为 M3U

- **WHEN** 队列含曲库内的 A、B 两首曲目，用户在队列浮层按下 `w`
- **THEN** 写出 `<数据目录>/exports/Queue.m3u`，内容按队列顺序含 A、B，状态栏显示导出路径

#### Scenario: 最近播放与最常播放导出

- **WHEN** 最近播放浮层显示 2 首曲目，用户按下 `w`
- **THEN** 写出 `<数据目录>/exports/Recently Played.m3u` 并包含这两首曲目
- **WHEN** 最常播放浮层显示 2 首曲目，用户按下 `w`
- **THEN** 写出 `<数据目录>/exports/Most played.m3u` 并包含这两首曲目

### Requirement: README 生成键位表唯一

`README.md` SHALL 只包含一份文档正文：一级标题 `# music-tui`、`## 功能特性 / Features` 与 `## 许可证 / License` 各恰好出现一次，库许可证段落以完整的 `MIT，详见 [LICENSE](./LICENSE)。` 结尾；生成键位表块 SHALL 只出现一次且与键位注册表一致。

#### Scenario: README 无重复正文

- **WHEN** 运行文档一致性测试检查 `README.md`
- **THEN** 各顶层标题只出现一次，许可段落完整无截断残留，生成键位表与注册表同步

### Requirement: 重复曲目报告浮层

键位注册表 SHALL 在全局作用域把 `library.duplicate_report` 绑定到 `7`；按下后在任意主视图 SHALL 打开重复曲目报告浮层，列出按重复判定身份（艺术家 / 专辑 / 标题）分组且成员数不少于 2 的曲目组，每组显示编号、艺术家、专辑、标题、成员数与最佳格式。浮层 SHALL 支持 `j`/`k`/`g`/`G`/PageUp/PageDown 与 `/` 过滤导航、`Enter` 播放所选组的最佳成员、`e` 把所选组成员加入队尾、`E` 加入下一首、`Esc` 关闭（过滤生效时先清除过滤）。无重复时显示本地化空提示；帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 打开重复报告

- **WHEN** 曲库含同一首歌的 MP3 与 FLAC 两个版本，用户在曲目列表按 `7`
- **THEN** 解析为 `library.duplicate_report` 并打开重复报告浮层，显示 1 个组、成员数 2 与最佳格式 `FLAC`

#### Scenario: 浮层内操作与关闭

- **WHEN** 重复报告浮层打开且选中第一组，用户按 `e`
- **THEN** 该组全部成员按库顺序加入播放队列
- **AND** 按 `Esc` 后浮层关闭且回到原视图

### Requirement: 收听统计浮层键位

键位注册表 SHALL 在全局作用域把 `library.listening_stats` 绑定到 `8`，并在收听统计浮层作用域把 `listening_stats.close` 绑定到 `Esc`、把 `listening_stats.play_selected` 绑定到 `Enter`、把 `listening_stats.queue_append` 绑定到 `e`、把 `listening_stats.queue_insert_next` 绑定到 `E`；导航键 SHALL 在该作用域解析为导航动作。帮助浮层与 README 生成键位表 SHALL 列出`8` 与浮层键位。

#### Scenario: 全局键解析

- **WHEN** 用户在普通曲目列表按 `8`
- **THEN** 解析为 `library.listening_stats`

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开并按 `e` 或 `Enter`
- **THEN** 分别解析为 `listening_stats.queue_append` 与 `listening_stats.play_selected`

### Requirement: 收听统计浮层过滤键位

键位注册表 SHALL 在收听统计浮层作用域把 `library.search` 绑定到 `/`、把 `library.clear_filter` 绑定到 `Esc`（仅在过滤生效时优先于关闭）；过滤生效时 `Esc` SHALL 解析为 `library.clear_filter`，否则解析为 `listening_stats.close`。

#### Scenario: 过滤时 Esc 优先清除

- **WHEN** 收听统计浮层过滤生效且用户按 `Esc`
- **THEN** 按键解析为 `library.clear_filter` 而非 `listening_stats.close`

#### Scenario: 斜杠打开搜索

- **WHEN** 收听统计浮层打开且用户按 `/`
- **THEN** 按键解析为 `library.search`

### Requirement: 收听统计浮层导出 M3U

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.export_m3u` 绑定到 `w`，其他作用域 SHALL NOT 把该键解析为这个动作。触发时 SHALL 把已加载播放日志中仍有曲库记录的曲目（应用当前过滤查询时只含匹配曲目）按播放次数降序、标题升序、ID 升序写出到 `<数据目录>/exports/<收听统计标题>.m3u`，状态栏显示 `Exported to <路径>`；无播放记录时写出仅含 `#EXTM3U` 头的文件；写入失败显示 `Export failed: <原因>`。

#### Scenario: 导出播放过的曲目

- **WHEN** 收听统计浮层显示 3 首播放过的曲目（播放次数分别为 3、2、1），用户按 `w`
- **THEN** 写出 `<数据目录>/exports/Listening stats.m3u`，文件按播放次数降序含这 3 首曲目，状态栏显示导出路径

#### Scenario: 过滤后导出与空日志

- **WHEN** 收听统计浮层过滤查询生效时按 `w`
- **THEN** 导出的文件只包含过滤后仍有播放记录的曲目
- **WHEN** 播放日志为空时按 `w`
- **THEN** 写出仅含 `#EXTM3U` 头的文件

### Requirement: 收听统计浮层曲目操作键位

键位注册表 SHALL 在收听统计浮层作用域把 `library.add_to_playlist` 绑定到 `a`、把 `library.like` 绑定到 `L`、把 `library.track_info` 绑定到 `i`、把 `nav.jump_playing` 绑定到 `c`；其他作用域 SHALL NOT 把这些键解析为上述绑定之外的行为。帮助浮层与 README 生成键位表 SHALL 列出这些键位。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `a`、`L`、`i` 或 `c`
- **THEN** 分别解析为 `library.add_to_playlist`、`library.like`、`library.track_info` 与 `nav.jump_playing`

### Requirement: 重复曲目报告浮层曲目操作键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `library.add_to_playlist` 绑定到 `a`、把 `library.track_info` 绑定到 `i`、把 `library.like` 绑定到 `L`、把 `nav.jump_playing` 绑定到 `c`。帮助浮层与 README 生成键位表 SHALL 列出这些键位。

#### Scenario: 浮层键解析

- **WHEN** 重复曲目报告浮层打开且用户按 `a`、`i`、`L` 或 `c`
- **THEN** 分别解析为 `library.add_to_playlist`、`library.track_info`、`library.like` 与 `nav.jump_playing`

### Requirement: 收听统计艺术家导出键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.export_artists_m3u` 绑定到 `W`；触发时 SHALL 把最常播放艺术家排行中各艺术家的已播放曲目按排行榜顺序（同一艺术家内按播放次数降序、标题升序）写出到 `<数据目录>/exports/<艺术家导出名称>.m3u`，状态栏显示 `Exported to <路径>`；无排行时写出仅含 `#EXTM3U` 头的文件。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 导出艺术家排行曲目

- **WHEN** 收听统计浮层显示 Miles（2 次）与 Bill（1 次）的艺术家排行，用户按 `W`
- **THEN** 写出 `<数据目录>/exports/Listening stats artists.m3u`，文件按 Miles 的曲目在前、Bill 的曲目在后

### Requirement: 收听统计时间窗口切换键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.cycle_window` 绑定到 `d`；搜索输入作用域 SHALL NOT 把 `d` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `d`
- **THEN** 按键解析为 `listening_stats.cycle_window`
- **WHEN** 搜索输入框打开且用户按 `d`
- **THEN** 解析结果不是 `listening_stats.cycle_window`，字符作为查询输入

### Requirement: 重复曲目报告导出 M3U 键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.export_m3u` 绑定到 `w`；其他作用域 SHALL NOT 把 `w` 解析为该动作。触发时 SHALL 把当前显示的全部重复组（过滤生效时只含匹配组）的最佳格式成员按显示顺序写出到 `<数据目录>/exports/<重复报告标题>.m3u`，状态栏显示 `Exported to <路径>`；无重复组时写出仅含 `#EXTM3U` 头的文件。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 导出显示的最佳成员

- **WHEN** 重复曲目报告浮层显示 2 个重复组，用户按 `w`
- **THEN** 写出 `<数据目录>/exports/Duplicates.m3u`，文件按显示顺序包含两组各自的最佳格式成员，状态栏显示导出路径

#### Scenario: 仅浮层作用域生效

- **WHEN** 用户在普通曲目列表按 `w`
- **THEN** 按键不解析为 `duplicates.export_m3u`

### Requirement: 最近播放时间窗口切换键位

键位注册表 SHALL 在最近播放浮层作用域把 `replay.cycle_window` 绑定到 `d`；搜索输入作用域 SHALL NOT 把 `d` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 最近播放浮层打开且用户按 `d`
- **THEN** 按键解析为 `replay.cycle_window`
- **WHEN** 搜索输入框打开且用户按 `d`
- **THEN** 解析结果不是 `replay.cycle_window`，字符作为查询输入

### Requirement: 最常播放时间窗口切换键位

键位注册表 SHALL 在最常播放浮层作用域把 `top_played.cycle_window` 绑定到 `d`；搜索输入作用域 SHALL NOT 把 `d` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 最常播放浮层打开且用户按 `d`
- **THEN** 按键解析为 `top_played.cycle_window`
- **WHEN** 搜索输入框打开且用户按 `d`
- **THEN** 解析结果不是 `top_played.cycle_window`，字符作为查询输入

### Requirement: 浮层时间窗口预置循环

最近播放、最常播放与收听统计三个浮层的时间窗口循环键位 SHALL 按固定顺序循环 6 个预置窗口：全部时间 → 最近 1 天 → 最近 7 天 → 最近 30 天 → 最近 90 天 → 最近 365 天 → 全部时间；每次触发前进一档，循环结束后回到全部时间且不显示窗口标签。

#### Scenario: 循环顺序

- **WHEN** 用户在任一时间窗口浮层连续按 5 次 `d`（或 `replay` / `top_played` / `listening_stats` 对应的窗口键）
- **THEN** 标题窗口标签依次显示 `Last 1 day`、`Last 7 days`、`Last 30 days`、`Last 90 days`、`Last 365 days`
- **WHEN** 再按一次
- **THEN** 恢复全部时间且标题不再显示窗口标签

### Requirement: 搜索历史键位

键位注册表 SHALL 在搜索输入作用域把 `library.search_history_prev` 绑定到 `Ctrl+P`、把 `library.search_history_next` 绑定到 `Ctrl+N`、把 `library.search_history_delete` 绑定到 `Ctrl+X`；帮助浮层与 README 生成键位表 SHALL 列出这三个绑定。其他作用域 SHALL NOT 把这些键解析为搜索历史动作。

#### Scenario: 搜索输入中解析

- **WHEN** 搜索输入框打开且用户按 `Ctrl+P`、`Ctrl+N` 或 `Ctrl+X`
- **THEN** 分别解析为 `library.search_history_prev`、`library.search_history_next` 与 `library.search_history_delete`
- **WHEN** 用户在普通曲目列表按 `Ctrl+P`
- **THEN** 解析结果不是 `library.search_history_prev`

### Requirement: 收听统计浮层清空与撤销键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.clear_playlog` 绑定到 `C`、把 `listening_stats.undo_clear` 绑定到 `u`；搜索输入作用域 SHALL NOT 把这两个键解析为对应动作。帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `C` 或 `u`
- **THEN** 分别解析为 `listening_stats.clear_playlog` 与 `listening_stats.undo_clear`
- **WHEN** 搜索输入框打开且用户按 `C`
- **THEN** 解析结果不是 `listening_stats.clear_playlog`，字符作为查询输入

### Requirement: 收听统计浮层按曲目移除键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.remove_playlog` 绑定到 `x`；搜索输入作用域 SHALL NOT 把 `x` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `x`
- **THEN** 按键解析为 `listening_stats.remove_playlog`
- **WHEN** 搜索输入框打开且用户按 `x`
- **THEN** 解析结果不是 `listening_stats.remove_playlog`，字符作为查询输入

### Requirement: 重复曲目报告导出全部成员键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.export_all_m3u` 绑定到 `W`；其他作用域 SHALL NOT 把该键解析为这个动作。触发时 SHALL 把当前显示的全部重复组（过滤生效时只含匹配组）的每个成员按显示顺序与组内原有顺序写出到 `<数据目录>/exports/<全部成员导出名称>.m3u`，状态栏显示 `Exported to <路径>`；无重复组时写出仅含 `#EXTM3U` 头的文件。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 导出全部重复成员

- **WHEN** 重复曲目报告浮层显示两个重复组（每组 2 首），用户按 `W`
- **THEN** 写出 `<数据目录>/exports/Duplicates all.m3u`，文件按显示顺序包含全部 4 首曲目且组内保持原有顺序

#### Scenario: 过滤后导出与键位范围

- **WHEN** 浮层过滤查询生效时按 `W`
- **THEN** 导出的文件只包含匹配组的全部成员
- **WHEN** 用户在本地曲目列表按 `W`
- **THEN** 解析结果不是 `duplicates.export_all_m3u`

### Requirement: 分组视图导出 M3U 键位

键位注册表 SHALL 在分组视图作用域把 `library.export_group_m3u` 绑定到 `w`、把 `library.export_all_groups_m3u` 绑定到 `W`；本地曲库曲目列表、歌单作用域与其他浮层 SHALL NOT 把这两个键解析为上述动作（歌单列表的 `w` / `W` 仍为其自身的歌单导出动作）。帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 分组视图按 w 与 W 解析为分组导出

- **WHEN** 用户在专辑视图或艺术家视图分别按下 `w` 与 `W`
- **THEN** `w` 解析为 `library.export_group_m3u`，`W` 解析为 `library.export_all_groups_m3u`
- **AND** 两个动作出现在 README 分组视图键位表中

#### Scenario: 曲目视图不解析分组导出

- **WHEN** 用户在本地曲库平铺曲目列表按下 `w` 或 `W`
- **THEN** 不解析为 `library.export_group_m3u` 或 `library.export_all_groups_m3u`

### Requirement: 分组批量导出跳过未变化文件键位

分组视图 `library.export_all_groups_m3u`（`W`）SHALL 在写入前检查基础文件名的目标文件：若已存在且内容与待写内容逐字节相同则跳过写入并复用该文件；内容不同时按既有规则追加 `-2`、`-3` 后缀。状态栏提示仍显示导出的分组数与目录。

#### Scenario: 分组重复批量导出

- **WHEN** 用户在专辑视图按 `W` 导出后未改动曲库再次按 `W`
- **THEN** 不生成 `-2` 后缀文件，状态栏仍显示导出的分组数与目录

### Requirement: 曲目列表导出 M3U 键位

键位注册表 SHALL 在本地曲库曲目列表作用域与歌单曲目列表作用域把 `library.export_m3u` 绑定到 `w`；分组视图、歌单列表与各浮层 SHALL NOT 把该键解析为 `library.export_m3u`（它们仍解析为各自的导出动作）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 曲目列表按 w 解析为导出

- **WHEN** 用户在本地曲库平铺曲目列表或歌单曲目列表按下 `w`
- **THEN** 解析为 `library.export_m3u`
- **AND** 该绑定出现在 README 普通模式与歌单曲目键位表中

#### Scenario: 分组视图与浮层不解析为曲目列表导出

- **WHEN** 用户在专辑分组视图、歌单列表或队列浮层按下 `w`
- **THEN** 不解析为 `library.export_m3u`

### Requirement: 重复曲目报告排序键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.sort` 绑定到 `o`，其他作用域 SHALL NOT 把 `o` 解析为该动作；帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 帮助与 README 列出排序键位

- **WHEN** 用户查看重复曲目报告键位表
- **THEN** 可见 `o` 对应当前重复报告排序

### Requirement: 仅收藏筛选键位

键位注册表 SHALL 在 `local.tracks`、`local.groups`、`group` 与歌单曲目层级作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。歌单列表、各浮层与输入作用域 SHALL NOT 把 `F` 解析为 `library.only_favorites`。

#### Scenario: 本地曲库作用域解析

- **WHEN** 用户在本地曲目列表或分组视图按 `F`
- **THEN** 解析为 `library.only_favorites`
- **WHEN** 用户在歌单曲目列表按 `F`
- **THEN** 解析为 `library.only_favorites`
- **WHEN** 用户在歌单列表按 `F`
- **THEN** 解析结果不是 `library.only_favorites`

### Requirement: 倒序排序键位

键位注册表 SHALL 在 `local.tracks`、`local.groups` 与 `group` 作用域把 `library.sort_desc` 绑定到 `O`，在队列浮层作用域把 `queue.sort_desc` 绑定到 `O`，在歌单曲目层作用域把 `playlist.sort_desc` 绑定到 `O`；帮助浮层与 README 生成键位表 SHALL 列出这三个绑定。其他作用域 SHALL NOT 把 `O` 解析为这些动作。

#### Scenario: 各作用域解析

- **WHEN** 用户在本地曲目列表按 `O`
- **THEN** 解析为 `library.sort_desc`
- **WHEN** 用户在队列浮层或歌单曲目层按 `O`
- **THEN** 分别解析为 `queue.sort_desc` 与 `playlist.sort_desc`

### Requirement: 浮层倒序排序键位

键位注册表 SHALL 在最近播放浮层作用域把 `replay.sort_desc` 绑定到 `O`，在最常播放浮层作用域把 `top_played.sort_desc` 绑定到 `O`，在重复曲目浮层作用域把 `duplicates.sort_desc` 绑定到 `O`；帮助浮层与 README 生成键位表 SHALL 列出这三个绑定。其他作用域 SHALL NOT 把 `O` 解析为这些动作。

#### Scenario: 浮层作用域解析

- **WHEN** 用户在最近播放浮层、最常播放浮层或重复曲目浮层按 `O`
- **THEN** 分别解析为 `replay.sort_desc`、`top_played.sort_desc` 与 `duplicates.sort_desc`

### Requirement: 复制曲目路径

TUI SHALL 提供动作 `library.copy_path`，在本地曲目列表、歌单曲目、分组视图、队列/最近播放/最常播放/重复曲目/收听统计浮层、曲目信息浮层与全屏播放器中绑定按键 `y`（歌单列表的 `y` 仍为复制歌单）：触发时解析当前选中的曲目（浮层取当前游标项、曲目信息浮层取该浮层描述的曲目、全屏播放器取正在播放曲目、分组视图取当前分组首曲目、曲目列表取选中项，列表无选中项时回退到正在播放曲目），把其文件路径以 OSC 52 序列（`ESC ] 52 ; c ; <base64> BEL`）写入终端输出，并在状态栏显示 `Copied path: <路径>`（中文本地化为 `已复制路径：<路径>`）约 2 秒；无可用曲目或路径为空时状态栏显示 `No track to copy`（本地化）且不写出序列；写出失败时状态栏显示 `Could not copy path`（本地化）。该动作 SHALL 不影响屏幕渲染内容，且无需外部剪贴板工具。

#### Scenario: 复制本地曲目路径

- **WHEN** 用户在本地曲目列表选中一首曲目并按 `y`
- **THEN** 终端输出包含 `\x1b]52;c;<base64(路径)>\x07`
- **AND** 状态栏显示 `Copied path: <路径>`

#### Scenario: 浮层与分组视图同样生效

- **WHEN** 用户在队列浮层或分组视图中按 `y`
- **THEN** 分别复制队列当前选中条目的路径或当前分组首曲目的路径
- **AND** 歌单列表中 `y` 仍触发歌单复制

#### Scenario: 曲目信息浮层与全屏播放器复制路径

- **WHEN** 用户在曲目信息浮层按 `y`
- **THEN** 复制该浮层所描述曲目的路径并显示 `Copied path: <路径>`
- **WHEN** 用户在全屏播放器中按 `y`
- **THEN** 复制正在播放曲目的路径并显示 `Copied path: <路径>`

#### Scenario: 无曲目可复制

- **WHEN** 曲目列表为空且没有正在播放的曲目时按 `y`
- **THEN** 状态栏显示 `No track to copy` 且不输出 OSC 52 序列

#### Scenario: 帮助与文档

- **WHEN** 用户打开帮助浮层或查看 README 快捷键表
- **THEN** 相应作用域下列出 `y` 与“复制路径”说明

### Requirement: 队列与歌单条目跳到首尾

队列浮层、歌单曲目与歌单列表 SHALL 支持 `T` 与 `B` 快捷键把当前条目移动到列表最前或最后：队列移动后光标跟随被移动条目并记录 5 秒撤销快照（`u` 恢复原队列顺序）；歌单曲目移动后立即持久化并记录顺序撤销快照（`u` 恢复原顺序与光标）；歌单列表移动非内置收藏歌单在最前/最后位置并记录移动撤销快照（`u` 恢复原顺序）；已在目标位置时为无操作且不覆盖已有撤销快照；帮助与快捷键表列出这些动作。

#### Scenario: 队列条目移到最前并撤销

- **WHEN** 队列为 A、B、C，光标在 C，用户按 `T`
- **THEN** 队列变为 C、A、B 且光标仍在 C；按 `u` 后恢复 A、B、C

#### Scenario: 歌单曲目移到最后

- **WHEN** 歌单曲目为 A、B、C，光标在 A，用户按 `B`
- **THEN** 歌单顺序持久化为 B、C、A 且光标跟随 A；按 `u` 后恢复 A、B、C

#### Scenario: 歌单列表移动边界无操作

- **WHEN** 歌单列表顺序为 P1、P2，光标在 P1，用户按 `T`
- **THEN** 顺序不变且不产生新的撤销快照
- **WHEN** 用户按 `B`
- **THEN** 顺序变为 P2、P1 且 `u` 可恢复

### Requirement: 歌单添加曲目面板全部切换

歌单曲目层的添加曲目面板（input.addtracks 作用域）SHALL 把 `Ctrl+A` 绑定到 `playlist.add_tracks_toggle_all`：若当前列出（按搜索过滤与格式偏好）的曲目中存在尚未加入歌单的曲目，则把列出的全部曲目加入歌单；否则把列出的全部曲目移出歌单；结果为空时无操作；操作与逐条 `Enter` 使用相同的会话增量与持久化，按 `Esc` 关闭时汇总提示准确反映添加与移除数量；帮助与快捷键表 SHALL 列出该绑定。

#### Scenario: 全部添加

- **WHEN** 歌单已含 A，添加曲目面板列出 A、B、C，用户按 `Ctrl+A`
- **THEN** B、C 被加入歌单，A 保持不变，`Esc` 汇总提示添加 2 首

#### Scenario: 再次按全部移出

- **WHEN** 列出曲目均已加入歌单后用户再次按 `Ctrl+A`
- **THEN** 列出的曲目全部被移出歌单

#### Scenario: 空结果无操作

- **WHEN** 搜索过滤没有任何匹配曲目，用户按 `Ctrl+A`
- **THEN** 歌单与会话增量均不变

### Requirement: 歌单列表随机播放键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.shuffle_play` 绑定到 `S`：按下后加载选中歌单曲目并以随机顺序从头播放（使用与 `playlist.reverse` 相同的可注入随机源），不修改已保存的歌单顺序；空歌单或空列表无操作；帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 S 随机播放

- **WHEN** 歌单列表光标位于含 3 首曲目的歌单，用户按 `S`
- **THEN** 解析为 `playlist.shuffle_play` 并以打乱后的曲目顺序从头播放
- **AND** 歌单在数据库中的保存顺序保持不变

#### Scenario: 空歌单无操作

- **WHEN** 光标位于空歌单，用户按 `S`
- **THEN** 不播放也不修改歌单，状态栏提示歌单为空

### Requirement: 添加到歌单浮层搜索键位

键位注册表 SHALL 在 「添加到歌单」浮层 作用域把 `library.search` 绑定到 `/`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。输入态 SHALL 复用 `library.search_play`、`library.search_cancel` 与导航键位；其他作用域的 `/` 解析 SHALL NOT 受影响。

#### Scenario: 浮层按斜杠打开搜索

- **WHEN** 用户在「添加到歌单」浮层按 `/`
- **THEN** 解析为 `library.search` 并聚焦共享搜索输入框

#### Scenario: 其他浮层作用域保持原绑定

- **WHEN** 用户在队列浮层按 `/`
- **THEN** 仍解析为 `library.search`，不进入「添加到歌单」浮层搜索态

### Requirement: 分组视图随机播放键位

键位注册表 SHALL 在分组视图作用域把 `library.shuffle_play_group` 绑定到 `S`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲目层、歌单曲目层、歌单列表与队列浮层对 `S` 的解析 SHALL NOT 受影响。

#### Scenario: 分组视图按 S

- **WHEN** 用户在专辑或艺术家分组视图按 `S`
- **THEN** 解析为 `library.shuffle_play_group` 并随机顺序播放整组
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 其他作用域 S 语义不变

- **WHEN** 用户在本地曲目层或歌单列表按 `S`
- **THEN** 解析结果分别不是 `library.shuffle_play_group`

### Requirement: 歌单列表倒序排序键位

键位注册表 SHALL 在歌单列表层作用域把 `playlist.list_sort_desc` 绑定到 `O`，帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域的 `O` SHALL NOT 解析为 `playlist.list_sort_desc`（曲库为 `library.sort_desc`、队列为 `queue.sort_desc`、歌单曲目层为 `playlist.sort_desc`）。

#### Scenario: 歌单列表层解析 O

- **WHEN** 光标位于歌单列表层的歌单上并按 `O`
- **THEN** 解析为 `playlist.list_sort_desc` 并反转当前歌单列表排序方向

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在本地曲库、队列浮层或歌单曲目层按 `O`
- **THEN** 分别解析为 `library.sort_desc`、`queue.sort_desc` 或 `playlist.sort_desc`，不触发 `playlist.list_sort_desc`

### Requirement: 可见曲目整批入队键位

键位注册表 SHALL 在本地曲库曲目列表、歌单列表、歌单曲目层、专辑 / 艺术家 / 曲风分组视图以及最近播放、最常播放、重复曲目与收听统计浮层作用域把 `queue.append_visible` 绑定到 `A`，帮助浮层与 README 生成键位表 SHALL 列出该绑定；队列、帮助、信息浮层与浮层搜索输入子作用域 SHALL NOT 把 `A` 解析为 `queue.append_visible`（搜索输入态继续作为文本输入）。

#### Scenario: 曲目列表层解析 A

- **WHEN** 本地曲库或歌单曲目层用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 分组视图解析 A

- **WHEN** 专辑、艺术家或曲风分组视图用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 歌单列表解析 A

- **WHEN** 歌单列表层级用户按 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 浮层解析 A

- **WHEN** 最近播放、最常播放、重复曲目或收听统计浮层打开时按下 `A`
- **THEN** 解析为 `queue.append_visible`

#### Scenario: 搜索输入态不触发

- **WHEN** 最近播放浮层搜索输入态下用户输入大写 `A`
- **THEN** 该字符进入搜索输入框，不解析为 `queue.append_visible`

#### Scenario: 其他作用域不受影响

- **WHEN** 队列、帮助或曲目信息浮层打开时按 `A`
- **THEN** 不解析为 `queue.append_visible`

### Requirement: 本地曲库随机播放键位

键位注册表 SHALL 在本地曲库曲目列表作用域把 `library.shuffle_play` 绑定到 `S`，帮助浮层与 README 生成键位表 SHALL 列出该绑定；歌单列表层、分组视图、歌单曲目层与队列浮层的 `S` SHALL 继续解析为各自的洗牌 / 随机重排动作，不解析为 `library.shuffle_play`。

#### Scenario: 本地曲库解析 S

- **WHEN** 本地曲库曲目列表用户按 `S`
- **THEN** 解析为 `library.shuffle_play`

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在歌单列表层、分组视图、歌单曲目层或队列浮层按 `S`
- **THEN** 分别解析为 `playlist.shuffle_play`、`library.shuffle_play_group`、`playlist.shuffle` 或 `queue.shuffle`

### Requirement: 曲风视图键位

键位注册表 SHALL 把 ActionID `library.view_genres` 绑定到物理键 `0`，作用于本地曲目列表、分组视图与下钻曲目列表（scope 与 `library.view_tracks` 相同），描述文案中英文均需存在；现有 `library.view_tracks` / `library.view_albums` / `library.view_artists` 绑定 `1` / `2` / `3` 保持不变。

#### Scenario: 按 0 进入曲风视图

- **WHEN** 用户在本地曲库曲目列表按 `0`
- **THEN** 解析为 `library.view_genres` 且浏览层级切到 Genres 视图

#### Scenario: 分组视图按 0

- **WHEN** 用户在 Albums 分组视图按 `0`
- **THEN** 浏览层级切到 Genres 视图且分组光标回到首项

#### Scenario: 搜索中按 0 被拒绝

- **WHEN** 本地搜索查询非空时用户按 `0`
- **THEN** 浏览层级不变并提示先清除搜索

### Requirement: 浮层另存为歌单键位

键位注册表 SHALL 把 ActionID `replay.save_playlist`、`top_played.save_playlist`、`duplicates.save_playlist` 与 `listening_stats.save_playlist` 分别绑定到物理键 `s`，作用于对应的最近播放、最常播放、重复曲目与收听统计浮层 scope，描述与提示文案中英文均需存在；队列浮层的 `s`（`queue.save_playlist`）保持不变。

#### Scenario: 按 s 解析为另存为歌单

- **WHEN** 用户在最近播放浮层按 `s`
- **THEN** 解析为 `replay.save_playlist`
- **WHEN** 用户在收听统计浮层按 `s`
- **THEN** 解析为 `listening_stats.save_playlist`

#### Scenario: 队列浮层不受影响

- **WHEN** 用户在队列浮层按 `s`
- **THEN** 仍解析为 `queue.save_playlist`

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

### Requirement: 全屏收藏键位

键位注册表 SHALL 在全屏播放器作用域（fullscreen）把 `library.like` 绑定到 `L`，与曲目列表、浮层保持同一物理键；触发时作用于正在播放曲目（全屏之上打开浮层时仍作用于浮层光标条目），切换其收藏状态并更新 `isFavorite`；无正在播放曲目时 SHALL 静默无操作。全屏视图下的 `L` SHALL NOT 触发歌单列表整单收藏。帮助浮层与 README 生成键位表 SHALL 在全屏分组列出该绑定。

#### Scenario: 全屏按 L 收藏正在播放曲目

- **WHEN** 用户在全屏播放器按 `L`
- **THEN** 解析为 `library.like` 并切换正在播放曲目的收藏状态
- **AND** 全屏控制条的心形图标随之更新

#### Scenario: 全屏无当前曲目静默

- **WHEN** 没有正在播放曲目时用户在全屏播放器按 `L`
- **THEN** 返回空命令且不显示错误

### Requirement: 重新开始当前曲目键位

新增动作 `playback.restart`，绑定 `z`，在普通列表视图与全屏播放器生效；
触发时把正在播放曲目跳回 0 秒并继续播放（暂停中则恢复播放），状态栏
显示本地化提示；无正在播放曲目时为无操作。系统 MUST 按上述规则执行。

#### Scenario: 列表中按 z 重播
- **WHEN** 曲目播放到中途时在列表视图按 `z`
- **THEN** 播放位置回到开头并继续播放，显示重播提示

#### Scenario: 全屏播放器按 z 重播
- **WHEN** 全屏播放器暂停中按 `z`
- **THEN** 播放位置回到开头并恢复播放

### Requirement: 鼠标滚轮滚动

TUI SHALL 启用终端鼠标上报，并把滚轮向下 / 向上（`MouseWheelDown` /
`MouseWheelUp`）分别映射为当前作用域内 3 次向下 / 向上导航动作（逐次经由与
键盘相同的 `j` / `k` 动作分发执行，沿用各作用域既有的边界夹紧与滚动规则），
覆盖曲目列表、分组视图、歌单列表与曲目、队列 / 最近播放 / 最常播放 / 重复
曲目 / 收听统计 / 帮助 / 信息 / 设置 / 添加到歌单浮层以及全屏歌词浏览；左键
按下的行选择另见「鼠标左键点击选择行」需求；左键释放、右键、中键与移动事件
MUST 被忽略且不改变任何状态。

#### Scenario: 曲目列表滚轮向下
- **WHEN** 本地曲目列表有 20 首且光标在第 1 行时收到一次滚轮向下事件
- **THEN** 光标移动到第 4 行

#### Scenario: 浮层滚轮向上
- **WHEN** 帮助浮层滚动位置大于 0 时收到一次滚轮向上事件
- **THEN** 滚动位置向上回退 3 行且不越过顶部

#### Scenario: 忽略其他鼠标按键
- **WHEN** 收到右键按下、左键释放或鼠标移动事件
- **THEN** 光标、滚动与选中状态保持不变

### Requirement: 鼠标左键点击选择行

鼠标左键点击可见数据行 SHALL 把光标移到该行（复用该作用域的光标与滚动规则并同步高亮与滚动窗口）。落在标题、搜索输入、分隔线、非芯片页脚区域、边框外或非数据行区域（如收听统计汇总与分组标题）的点击 MUST 被忽略且不改变任何状态；左键释放、右键、中键与移动事件保持忽略。覆盖曲目列表、分组视图、歌单列表与曲目、添加曲目面板、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层；设置、帮助、信息与添加到歌单浮层的行点击 MUST 被忽略（添加到歌单歌单行与设置字段行另见「鼠标点击添加到歌单与设置浮层行」；页脚芯片另见「鼠标点击浮层页脚芯片」；播放器控制图标另见「鼠标点击播放器控制栏」；状态栏徽章另见「鼠标点击状态栏徽章」）。全屏播放器及普通视图右侧迷你歌词面板显示已同步歌词且无浮层时，左键点击可见歌词行 SHALL 固定浏览光标到该行，再次点击同一行 SHALL 跳转到该行时间；标题、分隔线、边框、播放器面板、未同步歌词与浮层打开时点击 MUST 被忽略。

#### Scenario: 队列浮层点击行

- **WHEN** 队列浮层显示 5 行、滚动偏移为 0 时用户左键点击第 3 行
- **THEN** 队列光标移动到第 3 行且浮层保持打开

#### Scenario: 点击页脚不改变光标

- **WHEN** 用户左键点击列表底部的提示栏分隔线、页脚分隔线或芯片外的空白区域
- **THEN** 光标与选中状态保持不变

#### Scenario: 右键与拖动保持忽略

- **WHEN** 收到鼠标右键按下或鼠标移动事件
- **THEN** 光标保持不变

#### Scenario: 点击歌词行固定浏览光标并再次点击跳转

- **WHEN** 全屏播放器显示已同步歌词且处于跟随模式，用户左键点击面板中央下方的一行歌词
- **THEN** 浏览光标（`browseCenterIdx`）固定到该行并进入浏览模式
- **WHEN** 用户再次左键点击同一行
- **THEN** 播放位置跳转到该行的歌词时间并恢复跟随模式

#### Scenario: 点击迷你歌词面板歌词行固定并跳转

- **WHEN** 普通视图中右侧面板为歌词模式且显示已同步歌词，用户左键点击可见歌词行
- **THEN** 歌词浏览光标固定到该行
- **WHEN** 用户再次左键点击同一行
- **THEN** 播放位置跳转到该行的歌词时间并恢复跟随模式

#### Scenario: 点击歌词标题与边框被忽略

- **WHEN** 用户左键点击歌词面板标题行、分隔线或边框
- **THEN** 浏览光标与播放位置均不变

### Requirement: 帮助浮层内搜索

帮助浮层 SHALL 把 `/`（`overlay.help_search`）绑定
为打开共享搜索输入以过滤帮助条目：进入帮助搜索态后，标题行显示搜索输入与
搜索输入提示栏，帮助正文只保留键名或功能描述命中查询词每一项的条目（沿用
共享搜索分词：空白分隔 AND、双引号短语、`-` 排除、大小写不敏感子串），无
匹配条目的分区不显示；无任何匹配时显示共享的无结果空态。搜索态下 `Enter`
关闭输入并保留过滤（标题行显示查询词与清除提示），`Esc` 取消并清除过滤，
再次按 `/` 以当前查询词重新编辑；关闭帮助浮层（`Esc`、`?`、`q`）或多层
帮助返回时 MUST 清除帮助查询词。帮助浮层内 `j` / `k` 与 `PgDn` / `PgUp` 滚动 SHALL 继续作用于过滤后的内容。帮助搜索 SHALL NOT 修改任何
曲库、队列或设置状态。

#### Scenario: 按键名或描述过滤

- **WHEN** 用户在帮助浮层按 `/` 并输入 `queue` 后按 `Enter`
- **THEN** 帮助正文只显示键名或描述包含 `queue` 的条目，空分区被隐藏
- **AND** 标题行显示查询词 `queue` 与清除提示

#### Scenario: 取消搜索清除过滤

- **WHEN** 用户在帮助搜索输入中按 `Esc`
- **THEN** 帮助浮层保持打开并恢复显示全部条目

#### Scenario: 无匹配空态

- **WHEN** 用户在帮助搜索输入中输入不匹配任何条目的查询（如 `zzzzzz`）
- **THEN** 帮助正文显示无搜索结果空态且不显示任何分区；空态第二行 SHALL 显示本地化的编辑搜索提示（`Edit search` / `编辑搜索词`）与 `overlay.help_search` 的 `/` 芯片，而非清除筛选提示

#### Scenario: 关闭帮助清除查询

- **WHEN** 用户过滤帮助后按 `Esc`（或 `q`）关闭帮助浮层并再次打开
- **THEN** 帮助浮层显示全部条目且输入为空

#### Scenario: 重新编辑保留查询

- **WHEN** 用户过滤帮助并关闭输入后再次按 `/`
- **THEN** 搜索输入回填当前查询词并进入搜索态

### Requirement: 鼠标点击进度条跳转

TUI SHALL 把落在可见播放器进度条上的鼠标左键按下事件转换为跳转到该列对应的绝对播放位置：迷你播放器、迷你歌词面板与全屏播放器面板的进度条均生效，目标位置按点击列在进度条宽度中的比例（取列中心）乘以当前曲目时长计算，夹紧在 `[0, 时长]` 内；跳转保持当前播放/暂停状态不变，并沿用键盘跳转的状态栏提示反馈结果。进度条矩形之外的点击（时间行、空白、边框、播放器其余区域）MUST 被忽略且不改变播放位置（控制栏图标另见「鼠标点击播放器控制栏」需求）；时长为 0、无播放器或浮层打开时 MUST 被忽略；左键释放、右键、中键与移动事件保持忽略。

#### Scenario: 点击全屏进度条跳转

- **WHEN** 全屏播放器正在播放一首 2 分钟的曲目，用户左键点击进度条约 3/4 宽度的列
- **THEN** 播放位置跳转到约 1 分 30 秒处并保持播放状态

#### Scenario: 点击迷你播放器进度条跳转

- **WHEN** 普通视图右侧迷你播放器显示进度条，用户左键点击进度条最左列
- **THEN** 播放位置跳转到第一个单元格中心对应的比例处

#### Scenario: 点击进度条之外区域被忽略

- **WHEN** 用户左键点击进度条上方或下方的时间行、面板边框或进度条左右之外的列
- **THEN** 播放位置与播放状态保持不变

#### Scenario: 时长未知或浮层打开时忽略

- **WHEN** 播放器未加载曲目（时长为 0）或浮层打开时用户点击进度条区域
- **THEN** 不产生跳转也不改变任何状态

### Requirement: 歌单列表去重键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.list_dedupe_all` 绑定到 `D`；其他作用域 SHALL NOT 把 `D` 解析为该动作（歌单曲目层与队列浮层的 `D` 分别仍为 `playlist.dedupe` 与 `queue.dedupe`）；帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 帮助与 README 列出歌单列表去重键位

- **WHEN** 用户查看歌单列表键位表
- **THEN** 可见 `D` 对应全部歌单去重

### Requirement: 鼠标点击添加到歌单与设置浮层行

添加到歌单浮层（含 `/` 过滤与搜索结果）显示歌单行时，左键点击可见歌单行 SHALL 把歌单选择光标移到该行并保持浮层打开；新建歌单输入态、标题、搜索输入、分隔线、页脚与边框外的点击 MUST 被忽略。设置浮层显示字段行时（未过滤的全字段布局与 `/` 过滤后的字段布局），左键点击可见字段行 SHALL 把当前字段移到该字段；分组标题、空白行、提示行、分隔线、标题、页脚与边框外的点击 MUST 被忽略；内联文本编辑模式下所有左键点击 MUST 被忽略。

#### Scenario: 点击添加到歌单浮层的歌单行

- **WHEN** 添加到歌单浮层显示多个歌单时用户左键点击可见的第 2 个歌单行
- **THEN** 选择光标移动到该歌单且浮层保持打开

#### Scenario: 点击过滤后的添加到歌单行

- **WHEN** 添加到歌单浮层在 `/` 过滤后显示 2 个歌单且用户左键点击第 2 行
- **THEN** 选择光标移动到过滤结果中的第 2 个歌单

#### Scenario: 点击设置浮层的字段行

- **WHEN** 设置浮层显示全部字段时用户左键点击某字段所在行
- **THEN** 当前字段移动到该字段
- **WHEN** 用户左键点击分组标题行或空白行
- **THEN** 当前字段保持不变

#### Scenario: 设置浮层内联编辑忽略点击

- **WHEN** 设置浮层处于目录内联编辑模式时用户左键点击另一字段行
- **THEN** 当前字段与编辑状态保持不变

### Requirement: 鼠标点击标签栏切换标签

普通视图（无浮层）下，左键点击标签栏中标有 Playlists 或 Local 的标签区域 SHALL 直接切换到该标签，效果与按 `Tab` 切换后到达该标签一致（包括恢复本地库筛选、暂存/恢复搜索输入、离开歌单标签时清除歌单筛选、载入歌单列表或当前歌单曲目）；点击当前已激活标签 SHALL 无操作；点击标签栏最后一个标签右侧的空白区域、标签栏以外的行、全屏播放器视图、任一浮层打开时，以及左键释放、右键、中键与移动事件 MUST 被忽略且不改变当前标签。

#### Scenario: 点击 Local 标签

- **WHEN** 用户位于歌单标签且无浮层打开，左键点击标签栏的 Local 标签区域
- **THEN** 当前标签切换为 Local，本地库筛选与搜索输入按 `Tab` 切换相同的规则恢复

#### Scenario: 点击 Playlists 标签并载入歌单

- **WHEN** 用户位于 Local 标签、歌单列表为空，左键点击标签栏的 Playlists 标签区域
- **THEN** 当前标签切换为 Playlists 并触发歌单列表加载

#### Scenario: 点击当前标签与空白区域被忽略

- **WHEN** 用户左键点击当前已激活标签，或点击标签栏最右侧的空白区域
- **THEN** 当前标签保持不变

#### Scenario: 浮层与全屏时忽略标签栏点击

- **WHEN** 任一浮层打开或处于全屏播放器视图时，用户左键点击标签栏位置的坐标
- **THEN** 浮层、全屏视图与当前标签均保持不变

### Requirement: 队列缺失条目移至末尾键位

键位注册表 SHALL 在队列浮层作用域把 `queue.missing_last` 绑定到 `m`，帮助浮层与 README 快捷键表 SHALL 列出该绑定及其功能描述（把缺失条目移至队列末尾）。

#### Scenario: 队列浮层 m 解析为缺失条目移至末尾

- **WHEN** 队列浮层打开时按下 `m`
- **THEN** 按键解析为 `queue.missing_last` 并执行缺失条目移至末尾

#### Scenario: 帮助列出该键位

- **WHEN** 用户打开帮助浮层
- **THEN** 队列分区包含 `m` 与缺失条目移至末尾的说明

### Requirement: 浮层仅收藏键位

键位注册表 SHALL 在最近播放、最常播放、重复曲目与收听统计浮层作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库、分组与歌单曲目层级已有的 `F` 绑定保持不变。

#### Scenario: 浮层 F 解析为仅收藏

- **WHEN** 最近播放、最常播放、重复曲目或收听统计浮层打开时按下 `F`
- **THEN** 按键解析为 `library.only_favorites` 并切换该浮层的仅收藏筛选

### Requirement: 队列移除跳过条目键位

键位注册表 SHALL 在队列浮层作用域把 `queue.remove_skipped` 绑定到 `Y`，帮助浮层与 README 生成快捷键表 SHALL 列出该绑定及其功能描述（移除队列中已标记跳过的条目）。

#### Scenario: 队列浮层 Y 解析为移除跳过条目

- **WHEN** 队列浮层打开时按下 `Y`
- **THEN** 按键解析为 `queue.remove_skipped` 并移除队列中的跳过条目

#### Scenario: 帮助列出该键位

- **WHEN** 用户打开帮助浮层
- **THEN** 队列分区包含 `Y` 与移除跳过条目的说明

### Requirement: 队列浮层仅收藏键位

键位注册表 SHALL 在队列浮层作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成快捷键表 SHALL 列出该绑定。其他作用域已有的 `F` 绑定保持不变。

#### Scenario: 队列浮层 F 解析为仅收藏

- **WHEN** 队列浮层打开时按下 `F`
- **THEN** 按键解析为 `library.only_favorites` 并切换队列浮层的仅收藏筛选

### Requirement: 鼠标点击浮层页脚芯片

浮层页脚渲染的每个键位芯片（`❮键❯ 动作`，含标题区搜索输入提示行与底部提示行的注册表芯片）SHALL 记录其可点击矩形；鼠标左键按下落在某个芯片上时 SHALL 执行该芯片对应的动作，效果与按同一包装键完全一致（沿用该作用域既有的状态机与提示）。点击芯片之间或芯片右侧的空白、分隔线、页脚以外的行与文字 MUST 被忽略；芯片被窄宽度裁剪掉的部分 MUST 不可点击；左键释放、右键、中键与移动事件保持忽略。帮助与信息浮层的关闭与滚动纯提示芯片 SHALL 分别映射为关闭浮层与向下滚动一行。

#### Scenario: 点击队列浮层移除芯片

- **WHEN** 队列浮层显示多首曲目时用户左键点击页脚 `❮x❯ Remove` 芯片
- **THEN** 选中队列项被移除，效果与按 `x` 相同

#### Scenario: 点击最近播放浮层移除芯片

- **WHEN** 最近播放浮层有历史记录时用户左键点击页脚 `❮x❯ Remove` 芯片
- **THEN** 选中历史项被移除并记录可撤销快照，效果与按 `x` 相同

#### Scenario: 点击关闭芯片关闭浮层

- **WHEN** 队列浮层打开时用户左键点击页脚 `❮Esc❯ Close` 芯片
- **THEN** 队列浮层关闭，队列内容保持不变

#### Scenario: 点击设置编辑芯片

- **WHEN** 设置浮层处于浏览态且当前字段可循环取值时用户左键点击页脚 `❮Enter❯ Edit` 芯片
- **THEN** 当前字段按 `Enter` 的相同规则切换取值或进入编辑

#### Scenario: 点击芯片间空白被忽略

- **WHEN** 用户左键点击页脚芯片之间的空格或分隔线
- **THEN** 浮层、光标与队列保持不变

#### Scenario: 点击帮助浮层关闭芯片

- **WHEN** 帮助浮层打开时用户左键点击底部提示行的 `❮?❯ Close` 芯片
- **THEN** 帮助浮层关闭

### Requirement: 鼠标点击播放器控制栏

迷你播放器、迷你歌词面板与全屏播放器的控制栏图标 SHALL 记录其可点击矩形：左键按下上一曲图标执行上一曲，播放 / 暂停图标切换播放暂停，下一曲图标执行下一曲，播放模式图标循环切换播放模式，音量图标切换静音，收藏心形图标切换当前曲目收藏；效果与对应键盘动作一致。点击图标之间的空白、控制栏以外区域、控制栏图标未显示（Plain 图标集无心形）或浮层打开时的点击 MUST 被忽略且不改变任何状态；左键释放、右键、中键与移动事件保持忽略。

#### Scenario: 点击全屏播放器播放暂停

- **WHEN** 全屏播放器显示曲目控制栏，用户左键点击播放 / 暂停图标
- **THEN** 播放状态切换，效果与按空格相同

#### Scenario: 点击迷你播放器下一曲

- **WHEN** 普通视图右侧迷你播放器显示控制栏，用户左键点击下一曲图标
- **THEN** 执行下一曲，效果与按 `n` 相同

#### Scenario: 点击上一曲与播放模式

- **WHEN** 用户左键点击控制栏上一曲图标或播放模式图标
- **THEN** 分别执行上一曲或循环切换播放模式，效果与按 `p` 或播放模式键相同

#### Scenario: 点击音量与收藏图标

- **WHEN** 用户左键点击控制栏音量图标或心形图标
- **THEN** 分别切换静音或收藏当前曲目

#### Scenario: 点击控制栏空白被忽略

- **WHEN** 用户左键点击控制栏图标之间的空格、进度条或面板边框外区域
- **THEN** 播放状态、播放模式、音量与收藏均保持不变

### Requirement: 鼠标点击状态栏徽章

普通视图与全屏播放器底部状态栏显示的蓝色徽章（播放状态、Lo-Fi 档位、芯片状态、队列数量、歌词偏移、睡眠定时、倍速）SHALL 记录其可点击矩形：左键按下播放状态徽章切换播放暂停，Lo-Fi 徽章按 `r` 相同规则切换下一档降采样预设，芯片徽章切换 8-bit 模式，队列徽章打开队列浮层，歌词偏移徽章把当前曲目偏移归零，睡眠徽章取消睡眠定时，倍速徽章重置为 1.0x；效果与对应键盘动作一致。点击徽章之间的空白、瞬态消息 chip、提示芯片、不存在的徽章（窄终端被丢弃后）或文本区域 MUST 被忽略且不改变任何状态；左键释放、右键、中键与移动事件保持忽略。

#### Scenario: 点击队列徽章打开队列浮层

- **WHEN** 队列非空且状态栏显示队列数量徽章，用户左键点击该徽章
- **THEN** 队列浮层打开，效果与按 `4` 相同

#### Scenario: 点击睡眠徽章取消定时

- **WHEN** 睡眠定时开启且状态栏显示睡眠倒计时徽章，用户左键点击该徽章
- **THEN** 睡眠定时被清除并显示取消提示，效果与按 `T` 相同

#### Scenario: 点击倍速徽章重置速度

- **WHEN** 播放速度不为 1.0x 且状态栏显示倍速徽章，用户左键点击该徽章
- **THEN** 播放速度重置为 1.0x，效果与按 `|` 相同

#### Scenario: 点击 Lo-Fi 与芯片徽章

- **WHEN** Lo-Fi 档位开启或芯片模式激活时，用户左键点击对应状态栏徽章
- **THEN** 分别按 `r` 规则切换下一档 Lo-Fi 预设或切换 8-bit 模式

#### Scenario: 点击偏移徽章归零

- **WHEN** 当前曲目存在非零歌词偏移且状态栏显示偏移徽章，用户左键点击该徽章
- **THEN** 偏移归零并显示重置提示，效果与按 `Z` 相同

#### Scenario: 点击徽章间空白与消息 chip 被忽略

- **WHEN** 用户左键点击状态栏徽章之间的空格、瞬态消息 chip 或提示芯片
- **THEN** 播放状态、队列、睡眠定时与设置均保持不变

### Requirement: 重复曲目移除副本键位

键位注册表 SHALL 在重复曲目浮层作用域把 `duplicates.remove_duplicates` 绑定到 `X`；其他作用域 SHALL NOT 把 `X` 解析为该动作（本地曲库的 `X` 仍为 `library.prune_missing`）。帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 重复浮层 X 解析为移除副本

- **WHEN** 重复曲目浮层打开时按下 `X`
- **THEN** 按键解析为 `duplicates.remove_duplicates` 并进入或执行移除副本确认流程

#### Scenario: 帮助与 README 列出该键位

- **WHEN** 用户查看帮助浮层或 README 重复曲目键位表
- **THEN** 可见 `X` 对应移除重复副本（保留最佳版本）

### Requirement: 鼠标点击排序芯片

本地曲库与歌单曲目头部、歌单列表头部，以及队列 / 最近播放 / 最常播放 / 重复曲目 / 添加到歌单浮层标题行渲染的排序芯片（非默认排序字段或倒序时显示的字段名，必要时带 `↓` 后缀）SHALL 记录其终端可点击矩形：左键按下执行该作用域键盘 `o` 的等价排序动作（队列 `queue.sort`、最近播放 `replay.sort`、最常播放 `top_played.sort`、重复曲目 `duplicates.sort`、歌单列表与添加到歌单 `playlist.list_sort`、歌单曲目 `playlist.sort`、本地曲库 `library.cycle_sort`），保持该动作既有的循环顺序、光标与持久化行为；右键按下 SHALL 执行该作用域键盘 `O` 的等价倒序动作。排序芯片因宽度不足被省略、搜索输入态不显示芯片、浮层打开时底层列表芯片、芯片外空白或标题文字本身的点击 MUST 被忽略且不改变排序状态；点击前后渲染输出 MUST 与非点击键盘路径等价。

#### Scenario: 点击本地曲库排序芯片

- **WHEN** 本地曲库排序为标题时用户左键点击标题行排序芯片
- **THEN** 排序字段按 `o` 循环推进到下一档并持久化，行为与按 `o` 相同

#### Scenario: 右键排序芯片倒序

- **WHEN** 队列浮层显示排序芯片时用户右键点击该芯片
- **THEN** 队列排序方向按 `O` 相同规则切换并持久化

#### Scenario: 浮层打开时底层芯片不可点击

- **WHEN** 本地曲库显示排序芯片且用户打开任意浮层后左键点击原芯片位置
- **THEN** 排序状态保持不变

#### Scenario: 搜索态与省略芯片

- **WHEN** 搜索输入态打开或标题行宽度不足导致排序芯片未显示时用户点击原芯片区域
- **THEN** 排序状态保持不变
