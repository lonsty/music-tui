# app-shell Specification

## Purpose
定义应用外壳的稳定行为：顶层导航只暴露可用功能，启动时自动同步曲库，终端输入与鼠标策略、状态反馈、本地化以及设置面板的可见性保持一致。

## Requirements

### Requirement: 顶层导航仅包含可用功能

系统 SHALL 仅提供已实现的顶层 Tab（Library、Playlists），SHALL NOT 展示占位或“即将推出”页面。

#### Scenario: 循环切换 Tab

- **WHEN** 用户在任意主视图按 Tab
- **THEN** 焦点只在 Library 与 Playlists 之间循环
- **AND** 不出现 Online 或占位页面

### Requirement: 启动自动同步曲库

应用 SHALL 在启动后于后台对当前音乐目录执行增量同步，期间界面保持可交互并显示扫描状态。

#### Scenario: 正常启动

- **WHEN** 应用启动且已配置音乐目录
- **THEN** 后台开始增量同步
- **AND** 状态栏显示扫描中，界面仍可导航与播放

#### Scenario: 同步失败

- **WHEN** 增量同步返回错误
- **THEN** 状态栏显示本地化错误提示，并在标准时长（2 秒）后自动清除恢复正常状态栏
- **AND** 保持上一次成功加载的曲库可用

### Requirement: 全局重新扫描

触发 `global.reload` SHALL 在除搜索框与命名输入框外的任意 scope 立即触发对当前音乐目录的增量同步；设置编辑态 SHALL 先保存目录再触发；扫描进行中再次触发 SHALL 被忽略而不中断在途同步，并 SHALL 在状态栏显示扫描中反馈。该绑定 SHALL 来自键位注册表。

#### Scenario: 主视图重新扫描

- **WHEN** 用户在曲库或歌单主视图触发 `global.reload`
- **THEN** 开始同步并显示扫描状态
- **AND** 完成后报告当前曲目数量

#### Scenario: 浮层内重新扫描

- **WHEN** 用户在帮助、信息、队列或设置浮层触发 `global.reload`
- **THEN** 开始同步并显示扫描状态
- **AND** 浮层保持打开

#### Scenario: 设置编辑态重扫

- **WHEN** 用户在设置目录编辑态触发 `global.reload`
- **THEN** 目录先保存再开始同步

#### Scenario: 扫描中再次触发

- **WHEN** 同步正在进行时用户再次触发 `global.reload`
- **THEN** 不启动新的同步也不取消在途任务
- **AND** 状态栏显示扫描中反馈

#### Scenario: 搜索输入不重扫

- **WHEN** 搜索框或歌单命名框处于输入态且用户按下 `global.reload` 的绑定键
- **THEN** 不触发同步
- **AND** 按键不产生应用动作

### Requirement: 界面文案本地化

所有用户可见的状态、错误、确认、提示文案与键位 chip SHALL 来自当前语言资源，并在切换语言后立即生效。键位名称 SHALL 来自键位注册表，SHALL NOT 内嵌于文案正文。

#### Scenario: 中文界面错误

- **WHEN** 界面语言为中文且发生同步失败
- **THEN** 用户看到中文错误提示，其中不含英文句子

#### Scenario: 中文界面键位提示

- **WHEN** 界面语言为中文
- **THEN** 状态栏、浮层 footer 与帮助浮层的键位描述均为中文
- **AND** 不出现未翻译的原始文案 key

#### Scenario: 切换语言立即生效

- **WHEN** 用户在设置面板切换语言
- **THEN** 所有键位描述立即按新语言显示
- **AND** 键名保持一致

### Requirement: 鼠标滚轮捕获与原生文本选择

应用 SHALL 启用终端鼠标上报以支持滚轮滚动与左键点击选择行（详见
`keybinding-system` 的鼠标滚轮与鼠标左键点击需求）；左键释放、右键、中键与
移动事件 MUST 被忽略且不改变任何状态。用户仍可通过终端自身的 Shift+拖选 等
原生方式选择文本。系统 MUST 按上述规则执行。

#### Scenario: 选择文本

- **WHEN** 用户按住 Shift 在界面中拖选文本
- **THEN** 终端执行原生文本选择，而不是把事件交给应用

#### Scenario: 滚轮事件生效

- **WHEN** 用户在曲目列表或浮层中滚动鼠标滚轮
- **THEN** 当前作用域内光标或滚动位置按滚轮方向移动

#### Scenario: 左键选择行

- **WHEN** 用户在曲目列表左键点击可见的一行
- **THEN** 光标移动到该行

#### Scenario: 忽略其他鼠标事件

- **WHEN** 收到右键按下、左键释放或鼠标移动事件
- **THEN** 应用忽略该事件，光标、滚动与选中状态保持不变

### Requirement: 音量显示语义

扬声器图标旁的百分比 SHALL 以 1.0 音量为 100%；高于 1.0 时 SHALL 仍显示 100% 并附带增益标记，而不是显示超过 100 的百分比。

#### Scenario: 默认音量

- **WHEN** 音量值为 1.0
- **THEN** 控件显示 100%

#### Scenario: 增益音量

- **WHEN** 音量值为 1.5
- **THEN** 控件显示 100% 并带增益标记

### Requirement: 删除歌单确认一致

删除歌单确认浮层展示的按键提示 SHALL 与实际行为一致：Enter 确认删除，Esc 取消。

#### Scenario: 取消删除

- **WHEN** 确认浮层显示且用户按 Esc
- **THEN** 歌单保留且浮层关闭

#### Scenario: 确认删除

- **WHEN** 用户按 Enter
- **THEN** 歌单及其关联被删除

### Requirement: 瞬态状态栏提示自动清除

操作反馈类状态栏提示（例如加入歌单、从歌单移除、撤销恢复、已在歌单中、队列重复/入队、歌词偏移调整、收藏切换、转换失败、播放错误、保存失败）SHALL 在标准时长（2 秒）后自动清除；仅当提示覆盖在过期 tick 时已被新消息替换或主动清空时才不显示。持久引导文案（如空曲库提示）不受此限制。

#### Scenario: 加入歌单确认提示到期

- **WHEN** 用户在「添加到歌单」浮层确认把曲目加入某歌单
- **THEN** 状态栏显示已加入该歌单的提示
- **AND** 该提示设置过期时间并在 2 秒后的 tick 被清除

### Requirement: 分组视图未知名称本地化

Albums 与 Artists 分组视图中，缺失专辑名或艺术家名的分组显示标题 SHALL 使用当前界面语言对应的本地化文案（`unknown_album` / `unknown_artist`），SHALL NOT 直接显示英文哨兵 `Unknown Artist`；切换界面语言后分组视图标题 SHALL 以新语言渲染。

#### Scenario: 中文界面未知艺术家分组

- **WHEN** 界面语言为中文且曲库包含缺少艺术家标签的曲目，用户在 Artists 分组视图查看
- **THEN** 该曲目所在分组标题显示为「未知艺术家」
- **AND** 不显示英文 `Unknown Artist`

#### Scenario: 英文界面未知专辑分组

- **WHEN** 界面语言为英文且曲库包含缺少专辑名的曲目，用户在 Albums 分组视图查看
- **THEN** 该分组标题显示为 `Unknown Album`

### Requirement: 浮层在窄终端不溢出

帮助、信息、设置、队列与选择浮层的内容宽度 SHALL 受终端可用宽度约束；当终端宽度小于浮层最小宽度与边框/内边距/外边距之和时，浮层 SHALL 收缩到实际可用宽度（至少 1 列），渲染后的可见宽度 SHALL NOT 超过终端宽度。浮层渲染结果的行数 SHALL NOT 超过终端高度；当终端高度不足以完整容纳浮层固定结构时，超出终端高度的行 SHALL 被裁剪，且不出现负高度或 panic。

#### Scenario: 窄终端渲染浮层

- **WHEN** 终端宽度为 20 列时打开帮助、信息、设置或队列浮层
- **THEN** 浮层可见宽度不超过 20 列
- **AND** 不出现负宽度或横向溢出

#### Scenario: 矮终端渲染浮层

- **WHEN** 终端高度小于浮层最小高度（如 6 行）时打开帮助、信息、设置、队列或添加歌单浮层
- **THEN** 渲染完成且不触发 panic
- **AND** 渲染结果的行数不超过终端高度

### Requirement: 主视图在极窄终端不 panic 且不溢出

在任意终端宽度（包括 1–13 列的极窄终端）下渲染任何主视图（曲库列表、分组视图、歌单列表 / 曲目、迷你播放器、全屏视图）SHALL NOT panic；渲染结果的每一行可见宽度 SHALL NOT 超过终端宽度。布局内部宽度（曲库列表内宽、迷你播放器内宽、进度条宽度、渐变居中 padding）SHALL 夹紧为非负，且正常宽度下的渲染输出保持不变。

#### Scenario: 极窄终端渲染曲库主视图

- **WHEN** 终端宽度为 3 列时渲染曲库曲目列表
- **THEN** 渲染完成且不触发负长度 panic
- **AND** 每行可见宽度不超过 3 列

#### Scenario: 极窄终端全屏视图

- **WHEN** 终端宽度为 1 列时进入全屏视图
- **THEN** 渲染完成且不触发负长度 panic
- **AND** 每行可见宽度不超过 1 列

### Requirement: 终端窗口标题

应用 SHALL 随当前播放曲目与播放状态更新终端窗口标题（OSC 2），使后台标签页或窗口切换器显示当前曲目。无曲目时标题 SHALL 为 `music-tui`；有曲目时 SHALL 包含播放状态标记、曲目标题与艺术家并以 ` — music-tui` 结尾。标题 SHALL 仅在期望值变化时下发，避免重复序列。

#### Scenario: 无曲目

- **WHEN** 应用启动且没有可恢复的曲目
- **THEN** 终端窗口标题为 `music-tui`

#### Scenario: 播放曲目

- **WHEN** 一首标题为 Title、艺术家为 Artist 的曲目开始播放
- **THEN** 终端窗口标题变为 `▶ Title · Artist — music-tui`

#### Scenario: 暂停曲目

- **WHEN** 正在播放的曲目被暂停
- **THEN** 终端窗口标题变为 `⏸ Title · Artist — music-tui`

#### Scenario: 停止或播完

- **WHEN** 播放列表顺序播放结束或用户触发媒体停止
- **THEN** 终端窗口标题不包含曲目信息（回到 `music-tui`）

#### Scenario: 不重复下发

- **WHEN** 期望标题与最近一次已下发标题相同
- **THEN** 不返回窗口标题更新命令

### Requirement: 最近播放浮层可用

应用 SHALL 提供最近播放浮层，可从任意主视图打开与关闭；浮层 SHALL 为模态并覆盖当前视图，SHALL NOT 新增顶层 Tab 或占位页面。

#### Scenario: 任意视图打开最近播放

- **WHEN** 用户在曲库、分组或歌单视图触发 `replay.open`
- **THEN** 最近播放浮层显示在当前视图之上
- **AND** 顶栏 Tab 仍仅包含 Library 与 Playlists

### Requirement: 封面居中渲染缓存逐字节等价

TUI 在正常视图与全屏视图渲染封面占位块或封面图块时 SHALL 对同一曲目、同一目标宽度与同一终端颜色配置复用居中结果；缓存命中时输出 SHALL 与未缓存路径逐字节一致（包括 Ascii / ANSI256 / TrueColor 与宽字符封面行）。

#### Scenario: 缓存命中输出一致

- **WHEN** 同一曲目在相同终端尺寸与颜色配置下连续渲染两帧
- **THEN** 第二帧的封面区域与第一帧逐字节相同
- **AND** 与直接调用旧居中路径的输出逐字节相同

#### Scenario: 换歌或改尺寸后失效

- **WHEN** 切歌或终端宽度变化后渲染下一帧
- **THEN** 封面居中结果按新尺寸重新计算，不显示上一尺寸的填充

### Requirement: 面板边框直连渲染逐字节等价

曲目列表面板与右侧播放器面板的直连边框渲染 SHALL 与逐行居中/内边距加 lipgloss 样式回退路径逐字节等价：在 TrueColor、Ascii 与量化色彩 profile 下，含 CJK、emoji、SGR 样式、制表符、回车、超宽行与超多行内容时输出一致；满足直连条件的内容 SHALL 在一次测量中得到每行宽度与行边界并据此写行，不满足条件时 SHALL 回退到既有 lipgloss 渲染路径。

#### Scenario: 直连路径与旧实现一致

- **WHEN** 对同一批多行内容（含中文、SGR 序列、tab、回车、超宽行）分别调用直连边框渲染与既有居中+面板回退渲染
- **THEN** 两种路径输出逐字节相同，且超宽或含控制字符的内容走回退路径

#### Scenario: 布局无效时回退

- **WHEN** 内容行宽超过内宽或在行尾留下未重置的 SGR 样式
- **THEN** 布局判定为无效并返回回退标记，调用方使用 lipgloss 样式渲染得到相同结果

### Requirement: 架构文档状态归属表覆盖浮层状态组

`ARCHITECTURE.md` 的 TUI 状态模型表 SHALL 为 `App` 嵌入的每个状态组各列一行，包括最近播放、最常播放、重复曲目报告与收听统计浮层的状态组，并说明浮层快照在关闭时丢弃。

#### Scenario: 状态组表完整

- **WHEN** 检查 `ARCHITECTURE.md` 的状态模型表
- **THEN** 表中出现 `RecentState`、`TopPlayedState`、`DuplicatesState` 与 `ListeningStatsState` 行，且包含关闭浮层丢弃快照的说明

### Requirement: 曲目列表头部总时长注记逐字节等价

曲目列表与歌单曲目头部在计数后显示的总时长注记 SHALL 与 `fmt.Sprintf(<模板>, formatQueueTotalDuration(<总时长>))` 逐字节相同：不足一小时显示 `mm:ss`，一小时及以上显示 `H:MM:SS`，零或负时长不显示注记；中英文模板与任意非单一 `%s` 占位模板 SHALL 回退到格式化路径并得到相同结果。

#### Scenario: 多种时长与语言一致

- **WHEN** 分别以 0、45 秒、3 分 5 秒、1 小时 2 分 3 秒与 100 小时的总时长调用直接写入路径与旧的模板格式化路径
- **THEN** 两者输出字符串与显示宽度完全相同
- **AND** 模板不含单一 `%s` 时仍得到与 `fmt.Sprintf` 相同的结果

### Requirement: 状态栏与分组计数文案逐字节等价

量化色彩 profile 下的状态栏队列计数 chip 与分组列表头部（及右侧计数列宽度测量）SHALL 与 `fmt.Sprintf(<模板>, <数量>)` 逐字节一致：单一 `%d` 模板不经过 fmt 直接写入数字，其余模板 SHALL 回退到 `fmt.Sprintf`；中英文模板对 0 到多位数量的输出与显示宽度相同。

#### Scenario: 计数文案与宽度一致

- **WHEN** 对 0、1、9、10、99、100、12345 等数量分别使用直接写入路径与 `fmt.Sprintf` 路径渲染 `queue_count` 与 `library_count` 模板
- **THEN** 两者输出字符串与显示宽度完全相同
- **AND** 含两个占位符或非 `%d` 占位符的模板仍得到与 `fmt.Sprintf` 相同的结果
