# music-tui

终端音乐播放器，基于 Go + Bubble Tea，支持本地 MP3 / FLAC / WAV / OGG、SQLite 曲库持久化、歌词与芯片音乐风格转换。

A terminal music player built with Go and Bubble Tea. Plays local MP3, FLAC, WAV and OGG files, persists the library in SQLite, shows synced lyrics, and can convert tracks to chiptune style via [p2chip](https://github.com/lonsty/p2chip).

---

## 功能特性 / Features

| 功能 | 说明 |
|------|------|
| 多格式本地播放 | 支持 MP3 / FLAC / WAV / OGG；暂停、继续、下一曲（`n`）；上一曲 `p`：当前曲目已播放 ≥3 秒时从头重播，否则回退到会话内已播放历史栈（最多 50 条）中上一首仍在曲库的曲目，历史为空时在当前可见列表中按行倒退并循环；切歌时自动播放；自动前进（`n` 或曲终）遇到无法打开的曲目时自动跳到下一首可播放曲目，队列中的坏条目被跳过丢弃 |
| 曲库持久化 | SQLite 存储曲目及完整标签（专辑艺术家、年份、曲目编号、流派等），启动无需重新扫描；本地曲目列表按 `X` 清理磁盘上已不存在的曲目并刷新列表 |
| 排序 | 默认按专辑艺术家 → 年份 → 专辑 → 曲目编号排列；`o` 键循环切换标题 / 专辑 / 年份 / 时长 / 格式音质 / 最近添加 / 曲风 / 播放次数 / 评分 / 最近播放排序并持久化；`O` 键切换当前字段的正序 / 倒序（持久化到 `sort_desc`），队列浮层与歌单曲目层的 `O` 同样切换其排序方向（可撤销） |
| 浏览视图 | 曲目（`1`）/ 专辑（`2`）/ 艺术家（`3`）/ 曲风（`0`）四种层级，支持下钻与返回；曲风分组按标签大小写不敏感合并（空标签归入未知曲风），共享分组视图的播放、随机播放、入队、加入歌单、收藏、导出与搜索过滤能力；曲目列表与歌单曲目头部在计数后显示当前显示曲目的总时长；专辑 / 艺术家 / 曲风层级 `A` 把当前显示的全部分组按显示顺序展开整批加入队列末尾（跳过已在队列曲目，支持 5 秒撤销），`I`/`H` 整组入队、`P` 整组播放、`S` 整组随机播放、`a` 整组加入歌单、`L` 整组切换收藏 |
| 格式偏好 | 全部 / 无损优先 / 仅无损 / 仅 MP3，偏好持久化 |
| 最近添加窗口 | 本地曲库（曲目列表、专辑/艺术家/曲风分组、分组下钻与分组曲目视图）按 `N` 在全部 / 近 1 / 7 / 30 / 90 / 365 天时间窗口间循环切换（UTC 日期，`AddedAt` 为空按窗口外排除），窗口持久化到 `local_added_window_days`（缺失或非法值回退全部时间），重启后恢复、`Esc` 清除时写回全部时间；标题栏显示窗口标签，状态栏显示窗口名称提示；与搜索、格式偏好、仅收藏筛选、分组与排序叠加，可见曲目总数/总时长与 `A` / `w` / `S` 批量操作跟随窗口结果；`Esc` 在清空搜索与仅收藏后清除窗口 |
| 仅收藏筛选 | 本地曲库曲目列表、下钻与专辑/艺术家分组视图按 `F` 只显示收藏歌单内的曲目与分组（标题显示仅收藏标签，`Esc` 清除，状态持久化到 `favorites_only`）；歌单曲目层级按 `F` 提供独立的仅收藏筛选（可与 `/` 搜索组合，标题显示仅收藏标签，状态持久化到独立的 `playlist_favorites_only` 设置并在重启或打开歌单时恢复，`Esc` 先清除筛选并写回 `0` 再返回歌单列表，不改写本地库设置；仅收藏或最近添加筛选导致列表为空时，本地曲目列表、下钻列表、分组视图与歌单曲目列表显示「当前筛选下没有曲目」空态、生效筛选标签与 `Esc` 清除提示，而不是通用空库文案） |
| 浮层倒序 | 最近播放（`5`）、最常播放（`6`）与重复曲目（`7`）浮层按 `O` 反转当前排序顺序并可用 `u` 撤销（最近/最常播放 5 秒内），重复浮层标题带 `↓` 标记 |
| 会话恢复 | 退出后再次打开自动恢复播放位置、音量、播放模式、Tab、本地浏览层级（曲目 / 专辑 / 艺术家 / 曲风，切换即时保存到 `local_view`）与光标位置等 |
| 芯片音乐模式 | `b` 键调用 p2chip 将当前曲目转换为 8-bit 风格，1.2 秒淡入淡出切换 |
| Lo-Fi 效果 | `r`/`R` 键实时切换 7 档虚拟采样率（含关闭，IIR 低通 + 采样保持） |
| 歌词 | 本地 `.lrc`/`.srt` 与内嵌 USLT 优先，在线来源兜底并缓存；支持时间偏移（`[` / `]` 与全屏 `,` / `.` 按可配置步长调整，设置面板 `歌词偏移步长` 字段在 0.1 / 0.25 / 0.5 / 1.0 / 2.0 秒之间循环并持久化到 `lyrics_offset_step`，默认 0.5 秒，`Z` 把当前曲目偏移归零并删除已保存的偏移）与全屏歌词浏览 |
| 播放队列 | 临时队列支持“下一首播放”与“加入队尾”，队列面板显示每行时长与队列总时长，收藏集合加载后队列/最近/最常播放/收听统计浮层行首显示收藏心形标记，`L` 切换收藏、`c` 跳到正在播放项，`a` 把选中项加入歌单、`i` 查看曲目信息，可移除、移动、`S` 随机重排、`o` 按字段排序（循环含曲风与播放次数）、`D` 去重、`V` 反转、`X` 移除缺失、`m` 把缺失条目稳定移至末尾（保留各自相对顺序，支持 `u` 撤销）、（`w` 导出当前过滤后的可见条目）、`h` 标记跳过 / `H` 取消跳过（跳过条目以暗色 `⊘` 标记保留在队列中，但自动切歌与随机抽取会跳过它，全部跳过时回退到队列顺序；跳过状态随队列持久化，重启恢复），`Y` 把已标记跳过的队列条目全部移除并清空跳过标记（支持 `u` 撤销恢复原顺序与跳过标记）、`F` 仅收藏筛选（只显示收藏集合中的队列条目，可与 `/` 搜索与 `M` 隐藏跳过叠加，标题显示仅收藏芯片，状态栏提示开/关，筛选持久化到 `queue_favorites_only`，关闭浮层保持、重启后恢复，`Esc` 清除或队列操作级联清除时写回 `0`）、`M` 隐藏 / 显示跳过条目（隐藏状态持久化到 `queue_hide_skipped`，关闭浮层与重启后保持，`Esc` 清除过滤时写回 `0`；隐藏生效时标题显示 `⊘ N hidden` 隐藏计数芯片与 `M` 键提示，全部条目被隐藏且无搜索查询时显示专用空态与清除提示；非默认排序或倒序时标题追加本地化排序芯片如 `Title ↓`）、清空（入队、清空、移除、移动、重排、排序、反转、去重、移除缺失、缺失置后或跳过切换后 5 秒内可 `u` 撤销最近一次操作）与另存为歌单（`s`，过滤生效时只保存当前显示的条目）；每次队列或跳过标记变更立即写入 `queue_ids` / `queue_skipped`（退出时仍保存），重启后恢复（跳过已删除曲目） |
| 最近播放 | `5` 打开最近播放浮层（按 `F` 仅显示收藏曲目，可与 `/` 搜索与 `d` 窗口叠加，筛选持久化到 `recent_favorites_only`，关闭浮层保持、重启后恢复，`Esc` 清除或清空历史时写回 `0`；非默认排序或倒序时标题追加本地化排序芯片如 `Title ↓`），按最新在前显示历史曲目与相对播放时间（刚刚 / 分钟前 / 小时前 / 昨天 / 天前），`d` 在全部 / 近 1 / 7 / 30 / 90 / 365 天时间窗口间循环切换历史（标题显示窗口标签，导出与操作随窗口生效），支持重播、入队、收藏、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、逐条移除、`o` 按字段排序（标题 / 艺术家 / 专辑 / 格式 / 年份 / 时长 / 曲风 / 评分循环，评分排序已评分从高到低、未评分排最后，`O` 倒序时已评分从低到高、未评分仍排最后）、`A` 把当前显示（窗口与过滤生效）的曲目按顺序整批加入队列末尾（跳过已在队列与已移除曲目），`s` 将当前显示（窗口与过滤生效）的曲目按顺序另存为歌单（默认名 `最近播放`，重名自动追加 ` (2)` 后缀，跳过缺失曲目，空视图提示空态不创建）、清空与排序撤销（5 秒内 `u` 可撤销最近一次操作，关闭浮层恢复默认排序），历史持久化并去重置顶 |
| 播放统计 | 每首曲目累计播放次数与最近播放时间持久化；最常播放浮层（`6`）非默认排序或倒序时标题追加本地化排序芯片如 `Plays ↓`（与最近播放浮层一致）；曲目信息浮层（`i`）展示统计、添加时间、最近播放的相对/绝对时间、首播时间（`First played`）、最近 5 次播放记录（`Recent plays`，最新在前，来自播放日志）、所属歌单（`Playlists`，按歌单列表顺序列出包含该曲目的歌单）、已评分时的星级（`Rating`，实心星 ★ 与空心星 ☆ 共 5 格）、文件大小与解码得到的音频属性（采样率 / 声道 / 位深，如 `44.1 kHz · Stereo · 16-bit`），以及存在时的 `ReplayGain` 增益行（`<track> dB / <album> dB`，为零一侧省略）和 `Resume at` 续播位置行（`mm:ss`），`6` 打开最常播放浮层（按 `F` 仅显示收藏曲目，可与 `/` 搜索与 `d` 窗口叠加，筛选持久化到 `top_played_favorites_only`，关闭浮层保持、重启后恢复，`Esc` 清除或清空统计时写回 `0`；按次数排序、`d` 在全部 / 近 1 / 7 / 30 / 90 / 365 天时间窗口间循环切换并显示窗口标签、导出与操作随窗口生效、`o` 按字段排序（标题 / 艺术家 / 专辑 / 格式 / 年份 / 时长 / 曲风 / 评分循环，评分排序已评分从高到低、未评分排最后，`O` 倒序时已评分从低到高、未评分仍排最后）、`A` 把当前窗口与过滤下显示的曲目按顺序整批加入队列末尾（跳过已在队列与已移除曲目），`s` 将当前窗口内显示的曲目按顺序另存为歌单（默认名 `最常播放`，重名追加后缀，空视图不创建）、`a` 加入歌单、`i` 查看曲目信息、`c` 跳到正在播放、支持搜索与清空统计，5 秒内 `u` 可撤销清空或排序），清空最近播放历史不影响累计次数 |
| 曲目评分 | 每首曲目可打 0–5 星评分（默认 0 未评分，写入时截断越界值）；本地曲目列表、歌单曲目层、分组视图、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层、曲目信息浮层与全屏播放器（作用于正在播放曲目）按 `v` 把目标曲目评分循环推进一档（0→1→2→3→4→5→0）并立即写库，状态栏显示星级（`Rating: ★★★☆☆`）；曲目信息浮层在评分大于 0 时显示 `Rating` 星级行；全屏播放器在正在播放曲目评分大于 0 时于专辑行下方显示 5 格星级；增量重扫保留已有评分；`o` 排序循环新增评分排序（`rating`：已评分从高到低、未评分排最后，倒序时已评分从低到高、未评分仍排最后；评分修改后立即重排并保持光标） |
| 重复曲目报告 | `7` 打开重复曲目浮层：按 艺术家·专辑·标题 分组列出重复曲目组（每组显示成员数与最佳格式），支持搜索过滤、`F` 仅收藏筛选（任一成员在收藏中即保留，可与搜索叠加，筛选持久化到 `duplicates_favorites_only`，关闭浮层保持、重启后恢复，`Esc` 清除时写回 `0`）与 `o` 排序（身份 → 成员数降序 → 最佳格式质量升序循环，标题显示排序标签，`Esc` 关闭恢复默认）、`Enter` 播放最佳版本、`e` / `E` 把整组加入队尾 / 下一首播放、`A` 把显示各组的最佳成员按顺序整批加入队列末尾，`w` 导出显示的最佳成员为 M3U、`W` 导出显示分组的全部成员为 M3U、`s` 把显示的最佳成员另存为歌单（默认名 `重复曲目`，重名追加后缀，空视图不创建），`a` / `L` / `i` / `c` 打开加入歌单 / 整组收藏切换（任一成员已收藏则移出整组，否则收藏全组）/ 曲目信息 / 跳到正在播放；`X` 两次确认后移除当前显示各组中除最佳格式成员外的全部副本（曲库记录、歌单 / 历史 / 统计 / 播放日志 / 歌词偏移 / 续播引用及持久化队列中的对应条目一并清理，保留其余队列顺序；不删除磁盘文件，不可撤销，无副本时提示且不进入确认） |
| 收听统计 | `8` 打开收听统计浮层：从追加播放日志聚合总播放次数、总收听时长、最繁忙 UTC 日期、当前连续与最长连续收听天数、按日期倒序的每日统计、按星期分布（`By weekday`）、按小时分布（`By hour`，UTC 00..23 仅列有播放的小时）、播放次数最多的前 5 首曲目、最常播放艺术家、最常播放专辑与最常播放曲风区块（收藏集合加载后曲目行与艺术家/专辑/曲风区块行在组内任一曲目已收藏时行首显示收藏心形标记）（支持 `/` 过滤与 `F` 仅收藏筛选：只统计收藏曲目并同步重算汇总、每日、星期、小时、连续天数与排行，可与 `/` 叠加，筛选持久化到 `listening_stats_favorites_only`，关闭浮层保持、重启后恢复，`Esc` 清除时写回 `0`），支持 `j`/`k`/`g`/`G` 在曲目与艺术家/专辑/曲风区块行间导航、`Enter` 播放选中曲目或整组并关闭、`e` / `E` 加入队尾 / 下一首播放（整组入队 5 秒内可 `u` 撤销）、`Esc` 关闭（与 CLI `--listening-stats` 共用 `Store.ListeningStats` 聚合），`d` 在全部 / 近 1 / 7 / 30 / 90 / 365 天时间窗口间循环切换统计（标题显示窗口标签，导出随窗口生效），`w` 导出收听曲目（组行则导出该组）为 M3U、`W` 导出常听艺术家曲目为 M3U、`A` 把当前窗口与过滤下参与统计的曲目整批加入队列末尾，`s` 把当前窗口与过滤下显示的收听曲目（组行则保存该组曲目）另存为歌单（默认名 `收听统计`/组名，重名追加后缀，空视图不创建）、`C` 清空播放日志、`x` 移除选中曲目（组行则移除整组曲目）的全部播放日志（共享 5 秒内按 `u` 撤销，保留最近播放与累计统计），`a` / `L` / `i` / `c` 打开加入歌单 / 收藏（组行按整组任一成员已收藏则为移出整组，否则收藏全组）/ 曲目信息 / 跳到正在播放（不在最常播放时回退到包含正在播放曲目的艺术家/专辑/曲风组行） |
| 渐变色与跑马灯 | 播放中行和播放器标题使用当前 Catppuccin 主题（Mocha 默认，可切换 Macchiato / Frappé / Latte）的渐变；过长文本在列表与播放器中自动滚动 |
| 封面艺术 | 读取内嵌封面渲染为终端色块图（无内嵌封面时回退到同目录 `cover.*` / `folder.*` / `front.*` 图片），懒加载并缓存到磁盘 |
| 全屏播放器 | `f` 键切换（封面 + 播放信息 + 进度条 + 歌词面板 + 控制条）；`L` 收藏 / 取消收藏正在播放曲目，`v` 给正在播放曲目评分（已评分时专辑行下方显示 5 格星级） |
| 复制路径 | 在曲目列表、歌单曲目、分组视图、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层、曲目信息浮层与全屏播放器按 `y` 把当前选中曲目（信息浮层取所描述曲目，全屏取正在播放曲目）的文件路径以 OSC 52 序列写入终端剪贴板（无需 xclip/wl-copy 等外部工具，SSH 内同样可用；列表无选中项时回退到正在播放曲目），状态栏提示 `Copied path: <路径>`（2 秒后清除），无可复制曲目时提示 `No track to copy`；歌单列表的 `y` 仍为复制歌单 |
| 搜索过滤 | `/` 键实时搜索（搜索框内 `Ctrl+G` / `Ctrl+O` 跳到结果首行 / 末行，歌单添加曲目面板同理；`Ctrl+P` / `Ctrl+N` 在本次会话已提交的搜索查询历史中回退 / 前进，`Ctrl+X` 删除当前回填的历史条目并前移游标，前进越过最新一条恢复草稿，历史去重并保留最近 50 条；队列、最近播放、最常播放、重复曲目、收听统计、添加到歌单、歌单、帮助与设置浮层的搜索输入同样支持这三种历史键），曲目列表与歌单曲目列表支持 `A` 把当前显示的全部曲目（过滤 / 排序后）整批加入队尾（跳过已在队列的曲目，5 秒内 `u` 撤销）、`w` 导出当前显示曲目为 M3U；支持 `s:` 艺术家 `a:` 专辑 `t:` 标题 `f:` 格式 `g:` 流派 `y:` 年份 `p:` 路径 `n:` 曲目编号 `c:` 备注 `r:` 评分 `d:` 时长 `k:` 播放次数 前缀（`k:N` 精确匹配累计播放次数，`k:>=N` / `k:>N` / `k:<=N` / `k:<N` 比较，`k:A..B` 闭区间（`k:..N` / `k:N..` 单侧开放，未播放按 0，非法或倒置不匹配），`-k:...` 排除；`r:N` 精确匹配 N 星，`r:>=N` / `r:>N` / `r:<=N` / `r:<N` 比较与 `r:A..B` 区间（`r:..N` / `r:N..` 单侧开放，边界须在 0–5，非法或倒置不匹配），0–5 截断，`-r:...` 排除；`y:` 对纯数字或 `YYYY-MM-DD` 年份支持 `>=` / `>` / `<=` / `<` 比较与 `A..B` 闭区间（单侧可省略，无年份或非法年份不满足数值条件，非数值 `y:` 词项保持子串匹配，`-y:...` 排除）；`d:N` 秒、`d:m:ss`、`d:h:mm:ss` 与 `d:>=` / `d:>` / `d:<=` / `d:<` 比较，范围 `d:3:00..6:00`（含两端，任一侧可省略如 `d:..2:00`、`d:5:00..`，两侧都空或非法不匹配），未知时长按 0，格式非法不匹配，`-d:...` 排除）；曲目列表按 `S` 随机播放当前显示列表；空格分隔多个词项按 AND 匹配，双引号保留短语（如 `a:"kind of blue"`），前缀 `-` 排除词项（如 `-live`、`-f:mp3`、`-a:"kind of blue"`，单独的 `-` 与引号内的 `-` 按字面处理，歌单列表/设置列表名称过滤同样支持）；本地曲库、歌单、队列浮层、最近播放浮层与最常播放浮层使用同一套搜索语义 |
| 歌单与收藏 | 「添加到歌单」浮层支持 `/` 实时过滤（统一搜索语义，`Enter` 确认显示歌单，`Esc` 先清过滤再关闭，无匹配显示查询词空态）与 `o` / `O` / `V` 仅浮层内排序 / 倒序 / 反转（过滤后再排序、光标跟随原歌单、非默认排序时标题显示标签，排序持久化到 `add_to_playlist_sort` / `add_to_playlist_sort_desc` / `add_to_playlist_rev` 并在重启与重开时恢复且不改变歌单真实顺序）；歌单列表右侧显示曲目数与总时长（`N tracks · mm:ss`）；曲目列表行首在心形列标记已收藏曲目（收藏集合加载后显示，`L` 切换即时更新）；新建（提交后光标定位到新歌单；重名自动追加 ` (2)` 后缀，保留名 `favorites` 与空白名称被拒绝）/重命名/删除/复制歌单、`w` 导出 / `W` 批量导出过滤结果 / `b` 导入 M3U（如 `--export-playlist` / `--import-playlist` / `--list-playlists` / `--search` / `--stats` 等一次性命令行选项见[命令行](#命令行--command-line)）、`P` 从头播放整单、`I`/`H` 整单追加到队尾 / 下一首播放、歌单列表层 `A` 把当前显示的全部歌单（按显示顺序，应用名称过滤与缺失筛选）内的有效曲目整批加入队列末尾（跳过已在队列的曲目，5 秒内 `u` 撤销，无新增时提示已存在）、`J`/`K` 调整歌单顺序、`V` 反转歌单列表、`o` 按字段排序歌单列表、`D` 去重列表中全部歌单（与 `playlist.dedupe` / CLI `--dedupe-all-playlists` 同规则，5 秒内 `u` 按原顺序恢复全部被去重歌单）、`O` 反转当前排序方向、`S` 随机重排、`o` 按字段排序、`D` 去重（写回歌单）、`C` 清空当前歌单全部曲目（状态栏提示清空数量，5 秒内 `u` 撤销按原顺序恢复，空歌单按 `C` 无操作）、`X` 移除光标之后的全部曲目（保留光标曲目，5 秒内 `u` 撤销恢复原顺序）、移除与删除撤销（`u`，5 秒内）、歌单列表层 `L` 整单切换收藏（任一曲目已收藏则取消歌单内全部已收藏曲目，否则全部加入并提示变化数量）、缺失行提示（曲目数后显示 ` · N missing`）、`o` 排序循环含缺失曲目数（多到少，`O` 反转）、歌单列表层 `M` 仅显示含缺失曲目的歌单（筛选持久化到 `playlist_list_missing_only` 并随重启恢复，可与 `/` 名称过滤叠加，标题显示缺失筛选标签，`Esc` 先清名称查询再清缺失筛选并写回关闭）与 `X` 清理当前歌单缺失行、内置收藏歌单 |
| 设置搜索 | 设置浮层（`,`）内按 `/` 过滤设置字段：按本地化标签或当前值文本匹配（共享搜索分词：AND、引号短语、`-` 排除），仅显示命中的分区与字段，无匹配显示空态；`Enter` 保留过滤并显示查询词标签，`Esc` 取消清除，`j`/`k` 在命中字段间移动，关闭设置清除查询 |
| 设置面板 | `,` 键配置音乐目录、p2chip 参数、语言、格式偏好、图标集、主题（Mocha / Macchiato / Frappé / Latte，选中即切换并持久化）、右面板模式与折叠状态、曲库排序、在线歌词开关、ReplayGain 模式（关 / 曲目 / 专辑，选中即生效并持久化）、续播记忆开关（默认开，`resume_memory`）与均衡器预设（平坦 / 低音增强 / 高音增强 / 人声 / 摇滚，立即生效并持久化到 `eq_preset`），`Ctrl+R` 触发增量扫描 |
| 多播放模式 | 顺序 / 循环 / 单曲 / 随机 / 加权随机（按 `1 + 累计播放次数 + 3 × 收藏 + 2 × 评分` 权重从可见列表抽取下一首并排除刚播放曲目，切换时异步加载累计播放次数，评分变更下次抽取即生效） |
| 睡眠定时 | `t` 在 15 / 30 / 60 / 90 分钟、播完当前曲目与关闭之间循环，`T` 取消；状态栏显示剩余分钟倒计时（播完模式显示 `睡眠：播完当前曲目`），定时到期自动暂停并保留播放位置；播完模式在当前曲目自然结束后清除定时、暂停且不自动切歌 |
| ReplayGain | 扫描时读取 FLAC/OGG Vorbis Comment 与 MP3 ID3v2 TXXX 的 `REPLAYGAIN_TRACK_GAIN` / `REPLAYGAIN_ALBUM_GAIN` 标签（`+3.2 dB`、`-6.5dB` 等格式，缺失或非法为 0，重扫更新），存入曲库；设置面板 `ReplayGain` 字段在关 / 曲目 / 专辑间循环（设置键 `replay_gain_mode`，启动恢复、退出保存），播放（含切歌、恢复会话与芯片模式淡入淡出）时按所选模式把增益叠加到音量输出上（截断 ±15 dB，音量百分比与静音显示不变）；`--track-info` 与 `--track-info-json` 输出增益字段 |
| 从头重播 | 列表视图、歌单曲目与全屏播放器按 `z` 把正在播放曲目跳回开头并继续播放（暂停中恢复播放），状态栏提示 `已从头重播` |
| 续播位置记忆 | 播放、暂停、停止、退出与切歌时记录当前曲目位置（每 5 秒至多一次常规写入；`z` 重播清除该曲目位置），再次播放该曲目时从保存位置继续（位置 ≥5 秒且距曲尾 >5 秒，否则从头播放；播放到距曲尾 3 秒或 97% 以上清除保存位置）；设置面板 `续播记忆` 可整体开关（默认开），位置保存在 `track_resume` 表，`--clear-resume-positions` / `--list-resume-positions[-json]` 管理 |
| 均衡器预设 | 三段均衡器（低频 200 Hz 搁架、中频 1 kHz 峰值、高频 4 kHz 搁架，增益 ±6 dB 截断，平坦时透明直通）作用于普通播放与芯片模式淡入淡出链路；设置面板 `均衡器` 字段循环 平坦 / 低音增强（+4/0/-1 dB）/ 高音增强（0/0/+4 dB）/ 人声（-1/+3/+1 dB）/ 摇滚（+3/-1/+2 dB），切换立即作用于当前播放并在切歌时保持，状态栏显示 `均衡器：<预设>` |
| 快退快进步长 | 设置面板 `快退快进` 字段在 1 / 5 / 10 / 15 / 30 / 60 秒之间循环（设置键 `seek_step`，默认 5 秒，启动恢复、退出保存），`<` / `>` 与媒体键快退快进按该步长跳转，切换时状态栏提示 `快退快进：15s` |
| 音量步长 | 设置面板 `音量步长` 字段在 5% / 10% / 15% / 20% / 25% 之间循环（设置键 `volume_step`，默认 0.10，启动恢复、退出保存），`+` / `-` 与媒体键音量增减按该步长调整，切换时状态栏提示 `音量步长：15%` |
| 最近播放条数 | 设置面板 `最近播放条数` 字段在 5 / 10 / 15 / 20 之间循环（设置键 `recent_plays_limit`，默认 5，启动恢复；提示 `最近播放条数：10`），决定曲目信息浮层加载的最近播放记录条数 |
| 收听排行条数 | 设置面板 `收听排行条数`（英文 `Listening top list`）字段在 5 / 10 / 20 / 50 之间循环（设置键 `listening_stats_top_limit`，默认 5，取值夹紧 1..50，启动恢复），改变后收听统计浮层与 `--listening-stats[-json]` 及排行导出按新上限显示/导出各排行；命令行 `--listening-stats-top <N>` 可为单次调用覆盖上限 |
| 排序偏好持久化 | 歌单曲目层、队列浮层、歌单列表与最近播放 / 最常播放 / 重复曲目浮层以及添加到歌单浮层（`add_to_playlist_sort` / `add_to_playlist_sort_desc` / `add_to_playlist_rev`）的排序字段与方向分别持久化（设置键 `playlist_sort_order` / `playlist_sort_desc`、`queue_sort_order` / `queue_sort_desc`、`playlist_list_sort` / `playlist_list_sort_desc`、`recent_sort` / `recent_sort_desc`、`top_played_sort` / `top_played_sort_desc`、`duplicates_sort` / `duplicates_sort_desc`），最近播放 / 最常播放 / 收听统计浮层的 `d` 时间窗口也持久化（设置键 `recent_days` / `top_played_days` / `listening_stats_days`，取值 `0` / `1` / `7` / `30` / `90` / `365`），重启后恢复为下一次 `o` / `O` 的起点（浮层打开或数据重载时即按偏好排序与窗口过滤，关闭浮层不再重置）而不自动改写已保存的歌单或队列顺序；缺失或非法值回退默认（窗口回退全部时间）；非默认排序或倒序时，本地曲库与歌单曲目列表头部、歌单列表头部及添加到歌单浮层标题在过滤芯片后显示本地化排序字段芯片（倒序带 `↓`，搜索态隐藏，宽度不足省略） |
| 倍速设置字段 | 设置面板 `倍速` 字段在 0.5x / 0.8x / 1.0x / 1.2x / 1.5x / 2.0x 预设间循环（设置键 `playback_speed`，立即作用于播放器并持久化；状态栏显示倍速提示），与 `{` / `}` / `|` 键共享同一设置 |
| 状态反馈 | 音量、播放模式、Lo-Fi、歌词偏移与快进快退在状态栏显示本地化瞬态提示（2 秒自动清除） |
| 倍速徽章 | 播放速度不为 1.0x 时状态栏在睡眠定时徽章之后持久显示倍速徽章（如 ` 1.5x `），重置为 1.0x 后隐藏；终端过窄时按偏移 → 睡眠 → 倍速次序依次丢弃 |
| 帮助搜索 | 帮助浮层（`?`）内按 `/` 过滤键位条目：按共享搜索语义匹配键名或功能描述（AND、引号短语、`-` 排除），空分区隐藏，无匹配显示空态（附 `Edit search` / `/` 提示重新编辑查询词）；`Enter` 关闭输入并保留过滤（标题显示查询词 chip），`Esc` 取消并清除过滤，再次按 `/` 回填当前查询继续编辑；关闭帮助时清除查询 |
| 鼠标 | 启用终端鼠标上报：滚轮向下 / 向上在当前作用域内等同于按 3 次 `j` / `k`（曲目列表、分组视图、歌单列表与曲目、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计 / 帮助 / 信息 / 设置 / 添加到歌单浮层与全屏歌词浏览）；左键点击可见数据行把光标移到该行（曲目列表、分组视图、歌单列表与曲目、添加曲目面板、队列 / 最近播放 / 最常播放 / 重复曲目 / 收听统计浮层、添加到歌单浮层的歌单行、设置浮层的字段行，标题、分隔线、页脚、分组标题、空白行与边框外点击被忽略）；全屏播放器及普通视图右侧迷你歌词面板显示已同步歌词且无浮层时，左键点击可见歌词行把歌词浏览光标固定到该行，再次点击同一行跳转到该行时间；左键点击播放器进度条（迷你播放器、迷你歌词面板与全屏播放器）按点击列比例跳转到对应播放位置并保持播放 / 暂停状态，进度条外点击被忽略；迷你播放器、迷你歌词面板与全屏播放器的控制栏图标左键点击执行对应动作（上一曲、播放 / 暂停、下一曲、循环播放模式、静音、收藏当前曲目），图标间空白与浮层打开时点击被忽略；状态栏蓝色徽章左键点击执行对应动作（播放状态切换暂停、Lo-Fi 切换下一档预设、芯片切换 8-bit 模式、队列数量打开队列浮层、歌词偏移归零、睡眠定时取消、倍速重置为 1.0x），徽章间空白、瞬态消息 chip 与提示芯片点击被忽略；标签栏上左键点击 Playlists / Local 标签区域直接切换到该标签（当前标签、右侧空白、全屏与浮层打开时点击被忽略）；浮层页脚（含搜索输入提示行、底部提示行、帮助 / 信息浮层提示行）的键位芯片左键点击执行对应动作（如 `❮x❯ Remove`、`❮Esc❯ Close`、`❮Enter❯ Edit`），芯片间空白、分隔线与芯片外区域点击被忽略，窄宽度被裁剪掉的芯片不可点击；左键点击列表头与浮层标题行的排序芯片执行该作用域 `o` 的等价循环排序，右键点击排序芯片执行 `O` 的等价倒序切换（芯片被宽度省略、搜索输入态或浮层打开时底层芯片不可点击）；左键释放、右键（排序芯片外）、中键与移动事件被忽略 |

---

## 依赖 / Dependencies

### 系统依赖

```bash
# macOS — 必须
xcode-select --install   # 提供 clang（CGO 需要）
brew install ffmpeg      # 8-bit 模式的音频处理

# 8-bit 模式（可选，不使用时无需安装）
pip install p2chip onnxruntime 'scipy<1.12'
brew install fluidsynth
```

> **Linux**：需要 ALSA 开发库 (`libasound2-dev` / `alsa-lib-devel`) 以及 GCC。

### Go 依赖（自动管理）

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI 框架
- [Beep v2](https://github.com/gopxl/beep) — 音频播放
- [dhowden/tag](https://github.com/dhowden/tag) — 音频标签读取
- [id3v2](https://github.com/bogem/id3v2) — 读取内嵌 USLT 歌词
- [go-sqlite3](https://github.com/mattn/go-sqlite3) — SQLite（**需要 CGO**）

---

## 安装 / Installation

```bash
git clone https://github.com/lonsty/music-tui
cd music-tui

# 本地编译（CGO 必须启用）
CGO_ENABLED=1 go build -o music-tui ./cmd/music-tui

./music-tui ~/Music   # 首次运行指定目录
./music-tui           # 后续直接运行，目录从数据库读取
./music-tui --version # 查看版本
./music-tui --help    # 查看用法
```

`--version` / `-v` 输出版本号（本地默认构建显示 `dev`，`build.sh` 与正式发布注入 tag 版本号）后退出；`--help` / `-h` 输出用法后退出。

### 交叉编译 / Cross-compilation

使用 `build.sh`（需要 [zig](https://ziglang.org/)）：

```bash
brew install zig        # macOS 上安装 zig
chmod +x build.sh
./build.sh              # macOS 上：构建 macOS arm64/amd64 + Windows
                        # Linux 上：构建 Linux arm64/amd64 + Windows
```

> **Linux 目标**必须在 Linux 主机上构建（oto/v3 用 `pkg-config alsa` 查找 ALSA 头文件，macOS 上不存在）。  
> Linux 上需要先安装：`sudo apt install libasound2-dev`

也可以通过打 tag 触发 GitHub Actions 自动构建所有平台：

```bash
git tag v1.0.0 && git push origin v1.0.0
```

输出文件 (`bin/`)：

| 文件 | 平台 | 构建主机 |
|------|------|---------|
| `music-tui-darwin-arm64` | macOS Apple Silicon | macOS |
| `music-tui-darwin-amd64` | macOS Intel | macOS |
| `music-tui-linux-amd64` | Linux x86_64 | Linux |
| `music-tui-linux-arm64` | Linux ARM64 | Linux |
| `music-tui-windows-amd64.exe` | Windows x86_64 | macOS 或 Linux |

> **Linux 运行依赖**：`libasound2`（ALSA，桌面 Linux 均预装）和 glibc。  
> **Windows / macOS**：无额外运行时依赖。

---

## 快速上手 / Quick Start

首次启动会自动扫描音乐目录：

1. 默认扫描 `~/Music`；如需更换，按 `,` 打开设置面板
2. 在 **Directory** 栏填入音乐目录，按 `Enter` 保存
3. 任意主视图按 `Ctrl+R` 可随时增量重新扫描
4. 扫描在后台进行，完成后列表自动刷新；期间仍可操作
5. 曲库为空时，曲目列表 / 分组视图空态直接提示 `Ctrl+R` 重载曲库与 `,` 打开设置；空歌单空态提示 `a` 添加曲目与 `Ctrl+R` 重载

---

## 快捷键 / Keyboard Shortcuts

<!-- BEGIN GENERATED KEYS -->

### 全局 / Global

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Ctrl+C` | 立即退出 |
| `q` | 退出 |
| `Space` | 暂停 / 继续 |
| `n` | 下一首 |
| `p` | 上一首 |
| `<` | 快退 5 秒 |
| `>` | 快进 5 秒 |
| `+ / =` | 音量增大 |
| `-` | 音量减小 |
| `m` | 切换播放模式 |
| `M` | 静音 / 取消静音 |
| `b` | 切换 8-bit 音效（转换 + 淡入淡出） |
| `r` | Lo-Fi 降档（降低采样率） |
| `R` | Lo-Fi 升档（提升采样率） |
| `}` | 加速播放 |
| `{` | 减速播放 |
| `|` | 重置播放速度 |
| `F7` | 播放 / 暂停（媒体键映射） |
| `t` | 切换睡眠定时 |
| `F8` | 停止（媒体键映射） |
| `T` | 取消睡眠定时 |
| `F9` | 下一首（媒体键映射） |
| `F6` | 上一首（媒体键映射） |
| `F11` | 音量减小（媒体键映射） |
| `F12` | 音量增大（媒体键映射） |
| `4` | 打开播放队列 |
| `6` | 最常播放 |
| `f` | 切换全屏 |
| `5` | 打开最近播放 |
| `7` | 重复曲目报告 |
| `l` | 切换歌词 / 播放器面板 |
| `8` | 收听统计 |
| `\` | 折叠 / 展开右侧面板 |
| `Tab` | 切换标签页 |
| `?` | 显示此帮助 |
| `Ctrl+R` | 重新加载曲库 |

### 普通模式 / Normal

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `S` | 随机播放当前显示列表 |
| `z` | 从头重播当前曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `v` | 曲目评分（0-5 星循环） |
| `F` | 切换仅收藏筛选 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `X` | 从曲库移除缺失文件 |
| `w` | 导出曲目列表为 M3U |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `0` | 显示曲风视图 |
| `N` | 切换最近添加时间窗口 |
| `o` | 切换曲库排序方式 |
| `O` | 切换曲库倒序排序 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `Z` | 重置歌词偏移 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 分组视图 / Groups

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 打开分组 |
| `P` | 播放整组 |
| `S` | 随机播放整组 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 整组加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |
| `F` | 切换仅收藏筛选 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `I` | 整组追加到队列 |
| `H` | 下一首播放整组 |
| `w` | 导出分组为 M3U |
| `W` | 导出全部分组为 M3U |
| `1` | 显示曲目视图 |
| `2` | 显示专辑视图 |
| `3` | 显示艺术家视图 |
| `0` | 显示曲风视图 |
| `N` | 切换最近添加时间窗口 |
| `o` | 切换曲库排序方式 |
| `O` | 切换曲库倒序排序 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单列表 / Playlists

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 打开歌单 |
| `P` | 从头播放歌单 |
| `S` | 随机顺序播放歌单 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `Ctrl+Y` | 复制歌单名称 |
| `L` | 收藏 / 取消收藏 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `N` | 新建歌单 |
| `F2` | 重命名歌单 |
| `d` | 删除歌单 |
| `I` | 歌单追加到队列 |
| `X` | 移除歌单中的缺失曲目 |
| `H` | 下一首播放整个歌单 |
| `u` | 撤销删除或移动（5 秒内） |
| `J` | 歌单下移一位 |
| `K` | 歌单上移一位 |
| `V` | 反转歌单顺序 |
| `y` | 复制歌单 |
| `T` | 歌单移到最前 |
| `o` | 排序歌单列表 |
| `w` | 导出歌单为 M3U |
| `B` | 歌单移到最后 |
| `O` | 切换歌单列表倒序排序 |
| `W` | 导出过滤后的歌单为 M3U |
| `b` | 从 M3U 导入歌单 |
| `D` | 全部歌单去重 |
| `M` | 仅显示含缺失曲目的歌单 |
| `,` | 设置（音乐目录 · p2chip 选项） |

### 歌单曲目 / Playlist tracks

| 键 | 功能 |
|----|------|
| `Esc` | 返回歌单列表 |
| `Enter` | 播放选中曲目 |
| `z` | 从头重播当前曲目 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `i` | 曲目信息 |
| `v` | 曲目评分（0-5 星循环） |
| `F` | 切换仅收藏筛选 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `w` | 导出曲目列表为 M3U |
| `a` | 添加或移除曲目 |
| `C` | 清空歌单曲目（u 撤销） |
| `X` | 移除选中曲目及其后全部曲目（u 撤销） |
| `x` | 移除曲目 |
| `u` | 撤销移除或重排（5 秒内） |
| `J` | 曲目下移一位 |
| `K` | 曲目上移一位 |
| `T` | 曲目移到最前 |
| `S` | 随机重排歌单 |
| `B` | 曲目移到最后 |
| `o` | 排序歌单曲目 |
| `D` | 移除重复歌单曲目 |
| `V` | 反转歌单 |
| `O` | 切换歌单倒序排序 |
| `,` | 设置（音乐目录 · p2chip 选项） |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `Z` | 重置歌词偏移 |
| `[` | 歌词提前 0.5 秒 |
| `]` | 歌词延后 0.5 秒 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `e` | 加入队列末尾 |
| `E` | 插到下一首播放 |

### 添加到歌单浮层 / Add to playlist

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Enter` | 确认 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `N` | 新建歌单 |
| `V` | 反转歌单顺序 |
| `o` | 排序歌单列表 |
| `O` | 切换歌单列表倒序排序 |

### 全屏 / Fullscreen

| 键 | 功能 |
|----|------|
| `Esc / f` | 切换全屏 |
| `Enter` | 定位到选中歌词行 |
| `↑ / k` | 向上浏览歌词 |
| `↓ / j` | 向下浏览歌词 |
| `z` | 从头重播当前曲目 |
| `[ / ,` | 歌词提前 0.5 秒 |
| `] / .` | 歌词延后 0.5 秒 |
| `Z` | 重置歌词偏移 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |

### 搜索输入 / Search input

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Enter` | 播放选中曲目 |
| `Ctrl+J` | 从首个匹配项播放 |
| `↓` | 向下移动 |
| `↑` | 向上移动 |
| `Ctrl+G` | 跳到顶部 |
| `Ctrl+O` | 跳到底部 |
| `Ctrl+P` | 上一条搜索 |
| `Ctrl+N` | 下一条搜索 |
| `Ctrl+X` | 删除选中的搜索历史 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |

### 队列浮层 / Queue

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放队列选中的曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |
| `F` | 切换仅收藏筛选 |
| `x` | 移除曲目 |
| `C` | 清空播放队列 |
| `U` | 清除队列全部跳过标记 |
| `r` | 移除队列中到正在播放曲目为止的条目 |
| `l` | 试听队列选中曲目并保留队列 |
| `Y` | 移除队列中已标记跳过的条目 |
| `M` | 隐藏/显示跳过队列条目 |
| `u` | 撤销入队、清空、移除、移动、重排、排序或去重（5 秒内） |
| `D` | 移除重复队列条目 |
| `m` | 将缺失队列条目移至末尾 |
| `J` | 曲目下移一位 |
| `X` | 移除缺失队列条目 |
| `V` | 反转队列 |
| `s` | 队列保存为歌单 |
| `S` | 随机重排队列 |
| `h` | 跳过队列曲目 |
| `o` | 排序队列 |
| `H` | 取消跳过队列曲目 |
| `K` | 曲目上移一位 |
| `O` | 切换队列倒序排序 |
| `w` | 导出队列为 M3U |
| `T` | 曲目移到最前 |
| `B` | 曲目移到最后 |

### 最近播放 / Recent

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |
| `e` | 加入队列末尾 |
| `F` | 切换仅收藏筛选 |
| `E` | 插到下一首播放 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `C` | 清空历史 |
| `x` | 从历史中移除 |
| `u` | 撤销清空 / 移除（5 秒内） |
| `o` | 排序最近播放 |
| `w` | 导出最近播放为 M3U |
| `O` | 反转最近播放顺序 |
| `s` | 最近播放另存为歌单 |
| `d` | 切换历史时间窗口 |

### 最常播放 / Top played

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放选中的最常播放曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |
| `e` | 加入队列末尾 |
| `F` | 切换仅收藏筛选 |
| `E` | 插到下一首播放 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `C` | 清空播放统计 |
| `x` | 移除曲目播放统计 |
| `u` | 撤销清空 / 移除统计（5 秒内） |
| `o` | 排序最常播放 |
| `w` | 导出最常播放为 M3U |
| `O` | 反转最常播放顺序 |
| `s` | 最常播放另存为歌单 |
| `d` | 切换最常播放时间窗口 |

### 重复曲目 / Duplicates

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放最佳重复版本 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `e` | 重复组全部入队 |
| `v` | 曲目评分（0-5 星循环） |
| `E` | 重复组全部下一首播放 |
| `F` | 切换仅收藏筛选 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `o` | 排序重复曲目报告 |
| `u` | 撤销排序 |
| `W` | 导出全部重复成员为 M3U |
| `w` | 导出重复报告为 M3U |
| `O` | 反转重复曲目报告顺序 |
| `s` | 重复最佳版本另存为歌单 |
| `X` | 移除重复副本 |

### 收听统计 / Listening stats

| 键 | 功能 |
|----|------|
| `Esc` | 清除搜索筛选 |
| `Enter` | 播放最常播放曲目 |
| `j / ↓` | 向下移动 |
| `k / ↑` | 向上移动 |
| `g` | 跳到顶部 |
| `G` | 跳到底部 |
| `PgDn / Ctrl+D` | 向下翻页 |
| `PgUp / Ctrl+U` | 向上翻页 |
| `c` | 跳到正在播放 |
| `/` | 搜索（s: 艺术家  a: 专辑  t: 标题  f: 格式  g: 流派  y: 年份  p: 路径  n: 曲目编号  c: 备注  r: 评分  k: 播放次数  -: 排除） |
| `a` | 加入歌单 |
| `i` | 曲目信息 |
| `y` | 复制曲目路径 |
| `L` | 收藏 / 取消收藏 |
| `v` | 曲目评分（0-5 星循环） |
| `e` | 最常播放曲目加入队尾 |
| `F` | 切换仅收藏筛选 |
| `E` | 最常播放曲目下一首播放 |
| `A` | 把当前显示的全部曲目加入队列末尾 |
| `x` | 移除选中曲目的播放日志 |
| `w` | 导出收听曲目为 M3U |
| `C` | 清空播放日志 |
| `s` | 收听曲目另存为歌单 |
| `u` | 撤销清空播放日志（5 秒内） |
| `d` | 切换统计时间窗口 |
| `W` | 导出常听艺术家曲目为 M3U |

### 设置浏览 / Settings browse

| 键 | 功能 |
|----|------|
| `Esc` | 关闭 |
| `Enter` | 编辑字段 / 切换取值 |
| `↑ / k` | 向上滚动 |
| `↓ / j` | 向下滚动 |
| `/` | 搜索设置 |
| `Ctrl+R` | 重新加载曲库 |

### 设置编辑 / Settings edit

| 键 | 功能 |
|----|------|
| `Esc` | 取消 / 关闭 |
| `Enter` | 保存 |
| `Ctrl+R` | 重新加载曲库 |

<!-- END GENERATED KEYS -->

在“加入歌单”浮层中按 `N` 可直接新建歌单并加入当前曲目。

队列浮层中 `l` 试听当前选中的队列条目并关闭浮层，但不会从队列移除任何条目（缺失曲目只提示而不改动队列）；`r` 移除队列中从头部到正在播放曲目（含）的条目并记录快照，5 秒内可用 `u` 撤销；没有正在播放曲目或正在播放曲目不在队列中时不做改动并提示。

### 多媒体键映射 / Media Key Mapping

终端程序无法直接接收系统媒体键（⏯ ⏭ ⏮）。music-tui 的做法是：将以下 F 键定义为"媒体键接收端"，由用户通过系统工具把媒体键重映射为对应的 F 键，按下媒体键时系统实际发出的是 F 键事件，终端转发给 music-tui。

| F 键 | 功能 |
|------|------|
| `F6` | 上一曲 |
| `F7` | 播放 / 暂停 |
| `F8` | 停止 |
| `F9` | 下一曲 |
| `F11` | 音量减 |
| `F12` | 音量加 |

#### macOS — Karabiner-Elements（推荐）

[Karabiner-Elements](https://karabiner-elements.pqrs.org/) 是 macOS 上最可靠的按键重映射工具，无需命令行配置。

**方式一：图形界面（Simple Modifications）**

1. 打开 Karabiner-Elements → **Simple Modifications** 标签
2. 选择目标键盘，点击 **Add item**，添加以下映射：

| From（按下的键） | To（发送的键） |
|----------------|--------------|
| `rewind` | `f6` |
| `play_or_pause` | `f7` |
| `fastforward` | `f9` |
| `volume_decrement` | `f11` |
| `volume_increment` | `f12` |

**方式二：JSON 配置文件**

将以下内容保存为 `~/.config/karabiner/assets/complex_modifications/music-tui.json`，然后在 Karabiner-Elements → **Complex Modifications** → **Add rule** 中启用：

```json
{
  "title": "music-tui media keys",
  "rules": [
    {
      "description": "Map media keys to F6-F12 for music-tui",
      "manipulators": [
        {
          "type": "basic",
          "from": { "consumer_key_code": "rewind" },
          "to": [{ "key_code": "f6" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "play_or_pause" },
          "to": [{ "key_code": "f7" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "fastforward" },
          "to": [{ "key_code": "f9" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_decrement" },
          "to": [{ "key_code": "f11" }]
        },
        {
          "type": "basic",
          "from": { "consumer_key_code": "volume_increment" },
          "to": [{ "key_code": "f12" }]
        }
      ]
    }
  ]
}
```

> **注意**：此配置会将媒体键全局重映射为 F 键，macOS 系统自带的媒体控制（控制 Music.app 等）将不再响应。如需仅在终端聚焦时生效，可在 Complex Modifications 中为每条规则添加 `"conditions": [{"type": "frontmost_application_if", "bundle_identifiers": ["com.apple.Terminal", "com.googlecode.iterm2"]}]`。

#### macOS — skhd

[skhd](https://github.com/koekeishiya/skhd) 原生支持媒体键绑定，无需 Karabiner，更轻量。

```sh
brew install koekeishiya/formulae/skhd
skhd --install-service && skhd --start-service
```

**授权辅助功能**（必须，否则 skhd 无法监听按键）：

系统设置 → 隐私与安全 → 辅助功能 → 点击 `+` 添加 `/opt/homebrew/bin/skhd` → 开启开关

在 `~/.skhdrc`（或 `~/.config/skhd/skhdrc`）中添加：

```
play       : osascript -e 'tell application "System Events" to key code 96'   # F7 播放/暂停
previous   : osascript -e 'tell application "System Events" to key code 97'   # F6 上一曲
next       : osascript -e 'tell application "System Events" to key code 101'  # F9 下一曲
rewind     : osascript -e 'tell application "System Events" to key code 100'  # F8 停止
sound_down : osascript -e 'tell application "System Events" to key code 103'  # F11 音量减
sound_up   : osascript -e 'tell application "System Events" to key code 111'  # F12 音量加
```

重载配置：

```sh
skhd -r
```

> **注意**：skhd 拦截媒体键是全局生效的，系统其他应用（如 Music.app）将不再收到这些键。

#### Linux — xbindkeys + xdotool

```sh
# 安装工具
sudo apt install xbindkeys xdotool   # Debian/Ubuntu
sudo dnf install xbindkeys xdotool   # Fedora

# 生成默认配置
xbindkeys --defaults > ~/.xbindkeysrc
```

在 `~/.xbindkeysrc` 中追加：

```sh
# music-tui 媒体键映射
"xdotool key F7"
  XF86AudioPlay

"xdotool key F6"
  XF86AudioPrev

"xdotool key F9"
  XF86AudioNext

"xdotool key F8"
  XF86AudioStop

"xdotool key F11"
  XF86AudioLowerVolume

"xdotool key F12"
  XF86AudioRaiseVolume
```

```sh
# 重新加载配置（无需重启）
pkill xbindkeys; xbindkeys
```

> 提示：在主视图内用 `Space`/`n`/`p`/`+`/`-` 快捷键效果相同。浮层为模态，浮层内仍可用媒体 F 键、`Esc`、`?` 与 `Ctrl+R`。

## 命令行 / Command Line

`music-tui [music-dir]` 启动 TUI（首次启动指定音乐目录）并支持以下一次性命令行选项。

除直接启动 TUI 外，`music-tui` 还提供一次性命令行模式：打开本地数据库、完成一次读写后立即退出，不启动 TUI、不初始化音频。全部选项与完整说明以 `music-tui --help` 为准，下表按帮助输出的六个主题分组给出摘要。

- 一次性模式之间互斥：同时传入两个模式（如 `--history --top-played`、`--clear-queue --stats`）以退出码 2 退出并输出可读错误。
- 修饰旗标不属于模式：`--export-out <路径>` 配合 `--export-playlist` / `--search` / `--history` / `--top-played` 写出 M3U；`--absolute` 配合 M3U 导出模式写出绝对路径；`--query <查询>` 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` 筛选导出曲目，配合 `--history` / `--top-played` / `--scrobble-export`（含 JSON）过滤收听记录，配合 `--create-playlist` 按查询预置曲目，或配合 `--list-tracks[-json]` / `--queue-tracks[-json]` 过滤列表；`--sort-by-field <字段>` 配合 `--history` / `--history-json` / `--top-played` / `--top-played-json` 排序（字段为 `title` / `artist` / `album` / `format` / `year` / `duration` / `genre` / `rating` / `added` / `plays` / `last_played`）；`--sort-by <字段>` 配合 `--list-playlists[-json]`（字段为 `name` / `tracks` / `duration` / `added` / `missing`）、`--list-lyrics-offsets[-json]`（字段为 `path` / `offset` / `id`）及 `--list-tracks[-json]` / `--search[-json]`（含 `--export-out` 导出）/ `--playlist-tracks[-json]` / `--queue-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--sort-playlist` / `--sort-queue` 排序；`--limit <N>` 亦适用于 `--list-playlists[-json]`、 `--export-playlist` / `--export-queue` / `--export-all-playlists` 截断导出条数；`--query` 亦配合 `--export-all-playlists` 过滤每个歌单、`--export-queue` 过滤队列导出、`--queue-playlist[-next]` 过滤整单入队；`--dry-run` 配合清理、删除、排序、随机重排、复制、合并、改名、去重、队列入队 / 移动 / 反转 / 排序、歌单按路径或查询增删等写模式只打印 `Would ...` 预览而不改动数据。
- JSON 输出：`--*-json` 模式输出机器可读结果；数组无结果为 `[]`，对象无内容为 `{}`，时间为 UTC RFC3339 或 `null`，未知格式为 `Unknown`。字段契约见 `openspec/specs/cli-launcher/spec.md`。

**通用 / General**

| 选项 | 说明 |
|------|------|
| `-h`, `--help` | 按主题分组打印全部选项并退出 |
| `-v`, `--version` | 打印版本号并退出 |
| `--dry-run` | 预览任意受支持的写模式（清理 / 删除 / 排序 / 随机重排 / 复制 / 合并 / 改名 / 去重 / 队列变更 / 歌单曲目增删），只打印 `Would ...` 摘要，不改动数据；也适用于 M3U 导出模式（`--export-playlist` / `--export-queue` / `--export-all-playlists` / `--search`/`--list-tracks`/`--history`/`--top-played` 配合 `--export-out`），打印 `Would export N tracks to <路径>` 且不写文件；`--export-all-lyrics` 配合 `--dry-run` 打印 `Would export N lyrics files to <目录> (skipped M tracks without lyrics)` 且不创建目录 |
| `--sort-desc` | 修饰旗标：把 `--sort-by` / `--sort-by-field` 排序结果反转为相反顺序（稳定排序的并列项同样反转）；缺少排序字段时退出 2 |
| `--paths` / `--paths-json` | 输出解析后的数据目录、数据库文件、封面 / 歌词缓存目录与音乐目录（文本 / JSON） |
| `--completion <shell>` | 输出 bash / zsh / fish 补全脚本（由当前全部选项生成；zsh 为 `--名称:说明`，fish 带 `-d` 说明，bash 为 `--名称` 词表）；`--completion`、`--sort-by`、`--sort-by-field` 额外提供取值候选 |

**曲库 / Library**

| 选项 | 说明 |
|------|------|
| `--sync [目录]` | 增量扫描并同步曲库，打印新增 / 更新 / 删除数量；`--dry-run` 只比较 mtime 并打印 `Would sync: A added, U updated, R removed` |
| `--sync-json [目录]` | 同上，输出 `{added, updated, deleted, error}` JSON |
| `--search <查询>` / `--search-json <查询>` | 按与 TUI 相同的搜索语义匹配曲库，打印 `艺术家<TAB>标题<TAB>路径` 与 `Matched N tracks` / JSON 数组；配合 `--export-out` 导出 M3U（支持 `--dry-run`）；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断 |
| `--search-queue <查询>` | 把匹配曲目追加到持久化队列（跳过已排队 ID），打印 `Queued N tracks`；支持 `--dry-run`；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断后再入队 |
| `--search-queue-next <查询>` | 按共享搜索语义把匹配曲目按顺序插入持久化队列头部（跳过已排队 ID），打印 `Queued N tracks next`；支持 `--dry-run` 打印 `Would queue ... next`；可用 `--sort-by <字段>` 与 `--sort-desc` 排序、`--limit <N>` 截断后再插入 |
| `--search-json <查询>` | 同上查询，输出 JSON 数组（含 `album` 与 `rating` 评分字段，未评分为 0） |
| `--track-info <路径>` | 打印单曲完整元数据（标签、格式、时长、大小、音频属性、评分、统计、时间戳；含 `Rating: N/5` 评分、`Lyrics offset: <±秒>s` 已保存歌词偏移、`Replay gain: <track> dB / <album> dB` ReplayGain 行（无标签省略）、`First played` 首播时间、`Recent plays` 最近 5 次播放时间、`Resume at: <位置>` 续播位置（无保存位置省略）与 `Playlists` 所属歌单） |
| `--track-info-json <路径>` | 同上，输出单个 JSON 对象（含 `rating`、`lyrics_offset_ms`、`replay_gain_db` / `replay_album_gain_db`、`first_played_at`、`recent_plays`、`resume_position_ms`（无保存位置为 0）与 `playlists` 数组） |
| 曲目 JSON 的 `rating` 字段 | 全部曲目级 JSON 输出——`--search-json`、`--list-tracks-json`、`--playlist-tracks-json`、`--list-favorites-json`、`--playlist-diff-json`、`--queue-json`（仅存在于曲库的条目）、`--history-json`、`--top-played-json`、`--missing-files-json`、`--duplicate-report-json`（成员）、`--play-log-json` 与 `--session-json` 的 `last_track`——的每个曲目对象均含整数 `rating`（0–5，未评分为 0，越界值按 0–5 截断）；`--queue-json` 的缺失条目与 `last_track: null` 保持不变 |
| `--list-tracks` / `--list-tracks-json` | 按曲库默认顺序列出全部曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> tracks` / JSON 数组）；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断；`--list-tracks --export-out <路径>` 导出 M3U（支持 `--absolute` 与 `--dry-run`） |
| `--list-albums` / `--list-albums-json` | 按与 TUI 专辑视图相同的分组键聚合曲库：文本每组 `艺术家<TAB>专辑<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式` 并输出 `<N> albums`；JSON 数组字段 `artist`、`album`、`tracks`、`duration_ms`、`best_format`（空曲库 `[]`）；可用 `--query <查询>` 过滤分组字段、`--sort-by artist|album|tracks|duration` 排序（`tracks`/`duration` 降序）、`--limit <N>` 截断，只读 |
| `--list-artists` / `--list-artists-json` | 按曲目艺术家（回退专辑艺术家）聚合：文本每组 `艺术家<TAB>专辑数<TAB>曲目数<TAB>总时长毫秒` 并输出 `<N> artists`；JSON 数组字段 `artist`、`albums`、`tracks`、`duration_ms`（空曲库 `[]`）；默认按艺术家名升序，可用 `--query <查询>` 过滤艺术家名或成员专辑名、`--sort-by name|albums|tracks|duration` 排序（`albums`/`tracks`/`duration` 降序）、`--limit <N>` 截断，只读 |
| `--list-genres` / `--list-genres-json` | 按曲风标签（大小写不敏感合并，空曲风不计入）聚合：文本每组 `曲风<TAB>艺术家数<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式` 并输出 `<N> genres`；JSON 数组字段 `genre`、`artists`、`tracks`、`duration_ms`、`best_format`（空为 `[]`）；默认按曲风名升序，可用 `--query <查询>`（匹配曲风名或成员艺术家名）、`--sort-by name|artists|tracks|duration`（后三者降序）、`--limit <N>`，只读 |
| `--stats` | 打印曲库统计（曲目数、文件大小合计 `Total size: <大小>`、总时长、收听完成度 `Completion: <pct>%`（已播放过至少一次曲目的时长占曲库总时长百分比，保留一位小数）、格式分布、歌单数、历史条数、收藏数 `Favorites: N`、播放日志条数 `Play log entries: N`、已评分数 `Rated: N/总数`、固定六档评分分布 `Rating distribution: 5★ n, …, 0★ n` 与续播位置数量 `Resume positions: N`） |
| `--stats-json` | 同上，输出 JSON 对象（另含 `favorites`、`play_log_entries`、`rated`、六键对象 `rating_distribution`（`"0"`–`"5"`）、`listened_duration_ms`、`completion_percent` 与 `resume_positions` 字段） |
| `--listening-stats` / `--listening-stats-json` | 从每次成功播放的追加日志按 UTC 日期聚合：总播放次数、总收听时长、收听曲目数（文本 `Tracks listened: N` / JSON `tracks_listened`，受 `--query` 与时间窗口影响）、最繁忙日期、当前/最长连续收听天数（文本 `Current streak: N days` / `Longest streak: N days`，JSON `current_streak` / `longest_streak`）、按日期倒序的每日统计（文本 `YYYY-MM-DD<TAB>次数<TAB>时长` / JSON `days`）、按星期分布（文本 `Weekday: Mon..Sun<TAB>次数<TAB>时长` 仅列有播放的星期 / JSON `weekdays` 固定 7 项周一至周日）与按小时分布（文本 `Hour: 00..23<TAB>次数<TAB>时长` 仅列有播放的小时 / JSON `hours` 固定 24 项）与播放次数前 5 首曲目、前 5 位艺术家（文本 `Top artist: <艺术家><TAB><次数>` / JSON `top_artists`）、前 5 张专辑排行（文本 `Top album: <专辑><TAB><艺术家><TAB><次数>` / JSON `top_albums`）与前 5 个曲风排行（文本 `Top genre: <曲风><TAB><次数>` / JSON `top_genres`）；支持 `--query <查询>` 过滤与 `--limit <N>` 截断每日行数 |
| `--listening-stats-days <N>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：只统计最近 `N` 个 UTC 日（今日计为第 1 天，仅含该窗口内时间戳非零的播放日志行），同时作用于文本统计、JSON 统计与 `--listening-stats-export` 导出，并与 `--query` 叠加；`N` 须为正整数，单独使用报错（退出码 2） |
| `--listening-stats-top <N>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：为本次调用的收听排行（Top tracks / Top artists / Top albums / Top genres）设置条目上限 `N`（正整数，夹紧到 1..50），覆盖持久化设置 `listening_stats_top_limit`；文本、JSON 与 `--listening-stats-export-artists/albums/genres` 导出同时生效；单独使用或非正整数以退出码 2 退出 |
| `--play-log-m3u <路径>` | 与 `--play-log` 或 `--play-log-json` 同用：把列出的播放记录对应的曲目按新的在前顺序写出为扩展 M3U 文件（重复播放的曲目重复出现；遵守 `--days`、`--query`、`--limit`），打印 `Exported N tracks to <路径>`；支持 `--absolute`，`--dry-run` 只打印 `Would export N tracks to <路径>`；单独使用报错（退出码 2） |
| `--duplicate-report-m3u-all <路径>` | 与 `--duplicate-report` 或 `--duplicate-report-json` 同用：把每个显示分组（遵守 `--query` 与 `--limit`）的全部成员按报告顺序（组内按报告顺序）写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`、`--csv`（写出全部成员行的 CSV），`--dry-run` 只打印 `Would export N tracks to <路径>`；与 `--duplicate-report-m3u` 互斥，单独使用报错（退出码 2） |
| `--play-log` / `--play-log-json` | 按时间倒序列出追加播放日志中曲库仍存在的每一条播放记录（重复播放各占一条）：文本每行 `RFC3339<TAB>艺术家<TAB>标题<TAB>专辑` 并以 `<N> plays` 结尾，JSON 数组字段 `track_id`、`artist`、`title`、`album`、`path`、`duration_ms`、`format`、`played_at`（空日志 `[]`）；支持 `--days <N>`、`--query <查询>` 与 `--limit <N>` |
| `--listening-stats-export <路径>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：把收听统计涉及的已播放曲目（遵守 `--query`；播放次数降序、标题升序、ID 升序）写出为 M3U 文件并打印 `Exported N tracks to <路径>`；配合 `--dry-run` 只打印 `Would export N tracks to <路径>`；单独使用报错（退出码 2），支持 `--absolute` |
| `--listening-stats-export-artists <路径>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听艺术家排行中各艺术家的已播放曲目按艺术家排行顺序（同一艺术家内播放次数降序、标题升序、ID 升序）写出为 M3U 并打印 `Exported N tracks to <路径>`；遵守 `--query`、`--listening-stats-days`、`--absolute`、`--csv` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`）；单独使用或与 `--listening-stats-export` 同用报错（退出码 2） |
| `--listening-stats-export-albums <路径>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听专辑排行中各专辑的已播放曲目按专辑排行顺序（同一专辑内播放次数降序、标题升序、ID 升序）写出为 M3U 并打印 `Exported N tracks to <路径>`；遵守 `--query`、`--listening-stats-days`、`--absolute`、`--csv` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`）；单独使用或与 `--listening-stats-export` / `--listening-stats-export-artists` 同用报错（退出码 2） |
| `--listening-stats-export-genres <路径>` | 与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听曲风排行中各曲风的已播放曲目按曲风排行顺序（同一曲风内播放次数降序、标题升序、ID 升序）写出为 M3U 并打印 `Exported N tracks to <路径>`；遵守 `--query`、`--listening-stats-days`、`--absolute`、`--csv` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`）；单独使用或与任一其他 `--listening-stats-export*` 同用报错（退出码 2） |
| `--missing-files` / `--missing-files-json` | 报告曲库中路径已不存在于磁盘的曲目（`艺术家<TAB>标题<TAB>路径` 加 `<N> missing files` / JSON 数组；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断），只读 |；配合 `--export-out <路径>` 导出缺失清单（默认 M3U，`--csv` 为 CSV，`--absolute` 可配合 M3U，`--dry-run` 只打印预览） |
| `--prune-missing` | 删除曲库中文件已不存在的曲目，并清理其歌单引用、播放历史、累计统计与歌词偏移（支持 `--dry-run` 预览） |
| `--prune-duplicates` | 删除重复曲目各组中除最佳格式成员外的副本（重复身份、最佳成员与 `--query` / `--sort-by identity|count|quality` / `--limit` 语义同 `--duplicate-report`，仅清理过滤排序截断后显示的组），并清理其歌单引用、播放历史、累计统计、播放日志、续播位置与歌词偏移，同时从持久化播放队列 `queue_ids` 与 `queue_skipped` 中剔除被删副本并保持剩余顺序（支持 `--dry-run` 只打印 `Would remove N duplicate tracks` 预览）；不删除磁盘音频文件 |
| `--duplicate-report` / `--duplicate-report-json` | 报告按 艺术家/专辑/标题 判定的重复曲目组（文本 / JSON；可用 `--query <查询>` 保留任一成员匹配的组、`--limit <N>` 按组数截断），只读；`--duplicate-report-m3u` / `--duplicate-report-m3u-all` 导出同样遵守 `--sort-by`；`--sort-by identity|count|quality` 按身份 / 成员数降序 / 最佳格式质量升序排序（默认身份序，在 `--limit` 之前生效） |
| `--duplicate-report-m3u <路径>` | 与 `--duplicate-report` 或 `--duplicate-report-json` 同用：把每个重复组（遵守 `--query` 与 `--limit`）的最佳格式成员按报告顺序写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`，`--dry-run` 只打印 `Would export N tracks to <路径>`；单独使用报错（退出码 2） |

**歌单 / Playlists**

| 选项 | 说明 |
|------|------|
| `--export-playlist <名称>` | 导出歌单为 M3U（可用 `--export-out` 指定路径；`--query <查询>` 只导出匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断，`--absolute` 写绝对路径；支持 `--dry-run` 预览） |
| `--export-out <路径>` | `--export-playlist` / `--search` / `--history` / `--top-played` / `--list-tracks` / `--missing-files` / `--playlist-tracks` / `--export-queue` / `--list-favorites` / `--listening-stats-export*` / `--duplicate-report-m3u*` / `--play-log-m3u` 的输出路径（配合 `--csv` 时写出 CSV）；目标文件已存在且字节内容完全相同时跳过写入并打印 `Unchanged <路径> (<N> tracks)`，内容有变化或文件不存在时照常写出并打印 `Exported N tracks to <路径>` |
| `--absolute` | 配合 M3U 导出模式（`--export-playlist` / `--search`+`--export-out` / `--history` / `--top-played` / `--export-queue` / `--export-all-playlists`）把导出的曲目路径写成绝对路径，不改动数据库 |
| `--csv` | 修饰旗标：配合任一曲目列表导出（`--export-playlist` / `--playlist-tracks` / `--list-tracks` / `--search` / `--history` / `--top-played` 加 `--export-out`，或 `--export-queue`、`--export-all-playlists`、`--listening-stats-export`、`--duplicate-report-m3u`、`--duplicate-report-m3u-all`、`--play-log-m3u`）时把输出改为 UTF-8 CSV（表头 `artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path`，含逗号/引号/换行的字段按 RFC 4180 加引号并转义双引号）；`--export-all-playlists` 写出 `<名称>.csv`；未提供导出目标或与 `--absolute` 同用以退出码 2 退出 |
| `--import-playlist <路径>` | 导入 M3U 或 CSV 曲目列表为新歌单（`--import-name` 指定名称；支持 `--dry-run`）；M3U 路径行优先（`file://` URI 自动解码为本地路径），文件中没有任何路径行但含 `#EXTINF` 标题时按 `艺术家 - 标题`（或纯标题）大小写不敏感精确匹配曲库曲目，未匹配标题在 stderr 打印 `no track matches` 警告并继续导入 |
| `--import-name <名称>` | `--import-playlist` 的歌单名称；配合 `--import-all-playlists` 时为命名模板（`{name}` 替换为文件基名，不含占位符时作为文件基名前缀） |
| `--list-playlists` / `--list-playlists-json` | 列出歌单及曲目数（文本 / JSON，JSON 另含 `missing` 缺失行数字段；可用 `--query <查询>` 按名称过滤，语义同曲目搜索：空白分词 AND、双引号短语、字段前缀剥离为词干、大小写不敏感子串，下同；`--sort-by name|tracks|duration|added|missing` 排序、`--limit <N>` 截断） |
| `--playlist-tracks <名称>` / `--playlist-tracks-json <名称>` | 列出歌单曲目（文本 / JSON，`favorites` 不区分大小写；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--rename-playlist <旧名> --rename-to <新名>` | 重命名歌单（去除首尾空白；目标名已被占用或为保留名 `favorites` 时报错；支持 `--dry-run`） |
| `--delete-playlist <名称>` | 删除歌单（内置收藏不可删除；支持 `--dry-run`） |
| `--clear-playlist <名称>` | 清空指定歌单全部曲目并打印 `Cleared N tracks from <歌单名>`；支持 `--dry-run` 仅打印 `Would clear N tracks from <歌单名>` 预览；未知歌单退出 1，名称为空或与其它一次性模式组合退出 2 |
| `--remove-missing-from-playlist <名称>` | 删除指定歌单中曲目已不在曲库的孤立行并打印 `Removed N missing tracks from <歌单名>`；支持 `--dry-run` 仅打印 `Would remove ...` 预览；未知歌单退出 1，名称为空或与其它一次性模式组合退出 2 |
| `--remove-missing-from-all-playlists` | 对全部非收藏歌单移除孤立行，逐个输出有缺失的歌单行并打印汇总 `Removed N missing tracks from M playlists`；支持 `--dry-run` |
| `--trim-playlist <名称> --to-position <下标>` | 移除歌单从 0 起始下标及之后的全部曲目（下标为负退出 2，超过歌单长度时移除 0 首）并打印 `Removed N tracks from <歌单名>`；支持 `--dry-run` 仅打印 `Would remove N tracks from <歌单名>` 预览 |
| `--playlist-prepend <名称> --track <路径>…` | 把曲库中对应曲目按参数顺序插入歌单头部（位置 0，跳过已在歌单中的曲目），打印 `Prepended N tracks to <名称>`；支持 `--dry-run` 预览 `Would prepend ...` |
| `--playlist-add <名称> --track <路径>…` / `--playlist-remove <名称> --track <路径>…` | 向歌单追加 / 从歌单移除曲目（支持 `--dry-run`） |
| `--playlist-insert <名称> --track <路径>… --to-position <下标>` | 把曲库中对应曲目按参数顺序插入歌单从 0 起始的下标位置（每插入一首位置顺延一位，越界夹紧到末尾），跳过已在歌单中的曲目，打印 `Inserted N tracks into <歌单名> at position <下标+1>`；支持 `--dry-run` 仅打印预览；未知歌单/路径退出 1，缺少名称、`--track` 或 `--to-position` 退出 2 |
| `--playlist-insert-search <名称> --query <查询> --to-position <下标>` | 按共享查询语义匹配曲库曲目（可用 `--sort-by <字段>` 排序、`--limit <N>` 截断），按顺序插入歌单从 0 起始的下标位置（越界夹紧到末尾），跳过已在歌单中的曲目，打印 `Inserted N tracks into <歌单名> at position <下标+1>`；支持 `--dry-run` 仅打印 `Would insert ...` 预览；未知歌单退出 1，缺少名称、`--query`、`--to-position`、下标为负或与其它歌单增删模式及其他一次性模式组合时退出 2 |
| `--playlist-add-search <名称> --query <查询>` / `--playlist-remove-search <名称> --query <查询>` | 按与 `--search` 相同的查询语义把匹配曲目加入 / 移出歌单（跳过已存在 / 未在歌单中的曲目；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断；支持 `--dry-run`） |
| `--query <查询>` | 配合 `--export-playlist` / `--export-queue` / `--export-all-playlists` / `--playlist-tracks` / `--playlist-tracks-json` / `--list-tracks[-json]` / `--queue-tracks[-json]` 筛选输出曲目（队列与队列列表仅保留仍在曲库且匹配的条目），配合 `--playlist-add-search` / `--playlist-remove-search` / `--playlist-insert-search` 按查询增删插入，或配合 `--queue-insert-search` 按查询插入队列指定位置，或配合 `--queue-playlist-insert` 过滤后把歌单曲目插入队列指定位置，或配合 `--merge-playlist` 过滤后合并歌单，配合 `--queue-playlist[-next]` 按查询整单入队，或配合 `--create-playlist` 按查询预置新歌单曲目（与 `--track` 互斥） |
| `--sort-playlist <名称> --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`genre`、`artist_album`）重排并写回歌单（支持 `--dry-run`） |
| `--sort-playlists --sort-by <字段>` | 按字段（`name` 不区分大小写升序、`tracks` 曲目数降序、`duration` 总时长降序、`added` 创建时间升序未知排后、`missing` 缺失曲目数降序）排序全部非收藏歌单并持久化顺序（收藏固定首位；`--sort-desc` 反转；打印 `Sorted N playlists`；支持 `--dry-run` 预览 `Would sort N playlists`） |
| `--reverse-playlists` | 反转非收藏歌单顺序并持久化（打印 `Reversed N playlists`；支持 `--dry-run` 预览 `Would reverse N playlists`） |
| `--move-playlist <名称> --to-position <下标>` | 把歌单移动到 0 起始位置（越界夹紧；内置收藏不可移动；支持 `--dry-run`） |
| `--move-playlist-track <名称> --track <路径> --to-position <下标>` | 把歌单中指定曲目移动到 0 起始位置（越界夹紧；支持 `--dry-run`） |
| `--shuffle-playlist <名称>` | 随机重排歌单（支持 `--dry-run`） |
| `--reverse-playlist <名称>` | 反转歌单曲目顺序（支持 `--dry-run`） |
| `--copy-playlist <名称> [--copy-to <新名>]` | 复制歌单（支持 `--dry-run`） |
| `--prepend-playlist <源> --into-playlist <目标>` | 把源歌单曲目按顺序插入目标歌单头部（跳过已在目标中的曲目；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断；目标不存在时创建并追加重名后缀），打印 `Prepended N tracks into <目标>`；支持 `--dry-run` 预览 `Would prepend N tracks into <目标>` |
| `--merge-playlist <源> --into-playlist <目标>` | 把源歌单曲目追加到目标歌单（跳过重复；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序与 `--limit <N>` 截断后再合并；目标不存在时以合并子集新建；支持 `--dry-run` 仅打印 `Would merge N tracks into <目标>` 预览） |
| `--playlist-diff <源> --against-playlist <目标>` | 比较两个歌单：默认列出仅源歌单有的曲目，`--common` 列出交集，`--only-in-target` 列出仅目标歌单有的曲目（可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--playlist-diff-json <源> --against-playlist <目标>` | 同 `--playlist-diff`，输出 JSON 对象（`source` / `target` / `mode` / `count` / `tracks`；支持 `--query` / `--sort-by` / `--limit`） |
| `--export-all-playlists [--export-dir <目录>]` | 批量导出全部歌单到目录（内容与已有同名文件逐字节相同则跳过不产生副本；不覆盖已有文件；可配合 `--query <查询>` 过滤、`--sort-by <字段>` 排序、`--limit <N>` 截断每个歌单；支持 `--dry-run` 预览） |
| `--export-all-lyrics [--export-dir <目录>]` | 把每首可加载本地歌词（相邻文件优先，其次内嵌 USLT，不访问网络）的曲目写出到 `<目录>`（缺省数据目录 `lyrics-export`）：同步歌词写为 `<艺术家> - <标题>.lrc`（每行 `[MM:SS.CC] 文本` 并应用已保存歌词偏移，夹紧到不小于 0），纯文本歌词写为 `.txt`；同名不同内容追加 `-2`、`-3` 后缀，已存在且内容相同的文件不重写；无本地歌词的曲目跳过并计数，打印 `Exported N lyrics files to <目录> (skipped M tracks without lyrics)`；可配合 `--query` / `--limit` / `--dry-run`（`Would export ...`） |
| `--export-albums [--export-dir <目录>]` | 按与 TUI 专辑视图相同的分组键把每个专辑写出为 `<目录>/<艺术家> - <专辑>.m3u`（默认数据目录 `exports`，不覆盖已有文件而追加 `-2`、`-3` 后缀），打印 `Exported N albums to <目录>`；支持 `--query`、`--sort-by artist|album|tracks|duration`、`--limit`、`--absolute`、`--csv` 与 `--dry-run`（`Would export N albums to <目录>`） |
| `--export-artists [--export-dir <目录>]` | 按曲目艺术家（回退专辑艺术家）聚合，把每位艺术家的全部曲目写出为 `<目录>/<艺术家>.m3u`（不覆盖，后缀规则同上），打印 `Exported N artists to <目录>`；修饰旗标同 `--export-albums`（`--sort-by name|albums|tracks|duration`，`--dry-run` 打印 `Would export N artists to <目录>`） |
| `--export-genres [--export-dir <目录>]` | 为每种曲风写出 `<目录>/<曲风>.m3u`（`--csv` 为 `.csv`，不覆盖已有文件而追加 `-2`、`-3` 后缀），打印 `Exported N genres to <目录>`；修饰旗标同 `--export-albums`（`--sort-by name|artists|tracks|duration`，`--dry-run` 打印 `Would export N genres to <目录>`） |
| `--import-all-playlists <目录>` | 批量导入目录内全部 M3U / CSV 曲目列表为新歌单（支持 `--import-name <模板>` 自定义命名与 `--dry-run`） |
| `--dedupe-playlist <名称>` / `--dedupe-all-playlists` | 去除单个 / 全部歌单重复曲目（支持 `--dry-run`） |
| `--create-playlist <名称> [--track <路径>…] [--query <查询>]` | 新建歌单（给出 `--track` 时按参数顺序、或给出 `--query` 时按曲库默认顺序匹配的曲目预置新歌单并输出 `Created playlist <名称> (<N> tracks)`；`--query` 模式可用 `--sort-by <字段>` 排序、`--limit <N>` 截断，`--track` 模式不受影响；`--track` 与 `--query` 互斥；支持 `--dry-run`） |
| `--save-queue-playlist <名称>` | 把持久化队列保存为新歌单：先跳过缺失曲目，再用 `--query <查询>` 过滤、`--sort-by <字段>`（含 `plays`）/ `--sort-desc` 排序、`--limit <N>` 截断（空结果仍创建空歌单）；支持 `--dry-run` 预览 `Would save N tracks to <名称>` |
| `--favorite <路径>` / `--unfavorite <路径>` | 把曲库曲目加入 / 移出内置收藏歌单（可重复；只统计成员变化，支持 `--dry-run` 预览 `Would favorite N tracks` / `Would unfavorite N tracks`） |
| `--favorite-search <查询>…` / `--unfavorite-search <查询>…` | 按共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目，多条查询取并集去重，批量加入 / 移出内置收藏歌单（加入时跳过已收藏，移出时只移除已收藏），打印 `Favorited N tracks` / `Unfavorited N tracks`；支持 `--dry-run` 仅打印预览；空查询、两旗标同用、与 `--favorite` / `--unfavorite` 或其他一次性模式组合时退出 2 |
| `--favorite-playlist <名称>` / `--unfavorite-playlist <名称>` | 把指定歌单全部曲目加入 / 移出内置收藏歌单（仅统计成员变化），打印 `Favorited N tracks` / `Unfavorited N tracks`；支持 `--dry-run` 预览；未知歌单退出 1，名称为空或与其它收藏模式及其他一次性模式组合退出 2 |
| `--favorite-group <字段>=<值>` | 可重复选择器（字段 `artist` / `album` / `genre` / `album_artist`，不区分大小写；多条取并集去重），按 TUI 分组 `L` 规则切换收藏：并集内任一曲目已收藏则移除全部已收藏成员（`Unfavorited N tracks`），否则全部加入（`Favorited N tracks`）；支持 `--dry-run` 预览 `Would favorite/unfavorite N tracks` |
| `--list-favorites` / `--list-favorites-json` | 列出收藏歌单曲目（文本 / JSON，结构与 `--playlist-tracks[-json]` 相同；可用 `--query` / `--sort-by` / `--limit` 与 `--export-out <路径>` 导出 M3U/CSV（`--absolute` / `--csv` / `--dry-run` 支持）；空收藏输出空结果不报错） |
| `--clear-favorites` | 清空收藏歌单曲目（支持 `--dry-run` 预览 `Would clear N favorites`） |
| `--rate <路径>` | 配合 `--stars <0-5>` 把指定曲库曲目的评分设为该星级（可重复，只统计实际变化的曲目），打印 `Rated N tracks`；支持 `--dry-run` 预览 `Would rate N tracks`；路径不在曲库时报错退出 1 |
| `--rate-search <查询>` | 配合 `--stars <0-5>` 按共享搜索语义批量设置匹配曲目评分（可重复，多条查询取并集去重），打印 `Rated N tracks`；支持 `--dry-run` |
| `--rate-playlist <名称>` | 配合 `--stars <0-5>` 设置指定歌单（含 `favorites`）全部曲目的评分，打印 `Rated N tracks`；支持 `--dry-run`；未知歌单退出 2 |
| `--stars <0-5>` | 评分写模式的星级取值（0 为清除评分）；缺少 `--rate` / `--rate-search` / `--rate-playlist` 或越界时报错退出 2 |
| `--clear-ratings` | 把全部曲目评分归零并打印 `Cleared N ratings`；支持 `--dry-run` 预览 `Would clear N ratings` |

**播放队列 / Play queue**

| 选项 | 说明 |
|------|------|
| `--queue <路径>` | 向持久化队列追加曲目（可重复；支持 `--dry-run`） |
| `--queue-next <路径>` | 把曲目插入持久化队列头部（可重复，跳过已排队 ID；支持 `--dry-run`） |
| `--import-queue-next <路径>` | 把 M3U 或 CSV 曲目插入持久化队列头部（跳过已排队 ID 与未知路径；支持 `--dry-run`） |
| `--import-queue <路径>` | 把 M3U 或 CSV 曲目追加到持久化队列（支持 `--dry-run`） |
| `--export-queue <路径>` | 把持久化队列导出为 M3U（支持 `--absolute`；`--query <查询>` 只导出仍在曲库且匹配的曲目，`--sort-by <字段>` 只重排库内条目，`--limit <N>` 截断写出条数；支持 `--dry-run` 预览） |
| `--queue-tracks` / `--queue-json` | 查看持久化队列（文本 / JSON，含缺失条目标记；文本输出对已标记跳过的条目行尾追加 `\t⊘` 标记；`--queue-json` 的库内条目含布尔 `skipped` 字段表示是否被标记跳过；可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序库内条目（缺失条目保持原位，同 `--sort-queue`）、`--limit <N>` 截断） |
| `--queue-remove-playlist <名称>…` | 从持久化队列移除该歌单全部曲目的队列条目（可重复；未知歌单退出 1；支持 `--dry-run`，可与 `--queue-remove` 组合） |
| `--queue-remove-search <查询>…` | 按共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目并从持久化队列移除命中条目（可重复，多条取并集；可与 `--queue-remove`、`--queue-remove-playlist` 组合为同一次移除；支持 `--dry-run`；空查询退出 2） |
| `--queue-remove <路径>` | 从队列移除指定路径（可重复；支持 `--dry-run`） |
| `--queue-prune` | 移除队列中已不在曲库的条目（支持 `--dry-run`） |
| `--queue-skip <路径>` | 把仍在持久化队列中的对应曲库曲目标记为跳过（写入 `queue_skipped`；可重复；未知或未入队路径忽略；打印 `Skipped N queued tracks`；支持 `--dry-run` 打印 `Would skip ...`） |
| `--queue-skip-playlist <名称>…` | 把该歌单曲目中仍在持久化队列的条目全部标记跳过（可重复；未知歌单退出 1；可与 `--queue-skip` / `--queue-skip-search` / `--queue-unskip` 组合，同一曲目同时命中时以取消跳过为准；支持 `--dry-run` 打印 `Would skip ...`） |
| `--queue-skip-search <查询>…` | 按共享搜索语义匹配曲库曲目并把其中已入队的条目标记为跳过（可重复，多条取并集；空白查询退出 2；支持 `--dry-run`） |
| `--queue-unskip <路径>` | 清除队列曲目的跳过标记（可重复；可与 `--queue-skip` 同用，同一路径以取消为准；打印 `Unskipped N queued tracks`；支持 `--dry-run`） |
| `--queue-unskip-playlist <名称>…` | 清除该歌单曲目中仍在持久化队列的条目的跳过标记（可重复；未知歌单退出 1；可与 `--queue-skip` / `--queue-skip-playlist` / `--queue-skip-search` / `--queue-unskip` 组合，同一曲目同时命中时以取消跳过为准；支持 `--dry-run` 打印 `Would unskip ...`） |
| `--queue-unskip-search <查询>…` | 按共享搜索语义匹配曲库曲目并清除其中已入队条目的跳过标记（可重复，多条取并集；空白查询退出 2；可与跳过旗标组合；支持 `--dry-run`） |
| `--exclude-skipped` | 修饰旗标：与 `--export-queue` / `--save-queue-playlist` / `--queue-tracks` / `--queue-json` 同用时排除仍被 `queue_skipped` 标记跳过的队列条目，其余顺序与缺失条目处理不变；缺少上述模式时退出 2 |
| `--queue-missing-last` | 把持久化队列中已不在曲库的缺失条目移到末尾（保持两组内部相对顺序；打印 `Moved N missing entries to the end of the queue`；支持 `--dry-run` 仅打印 `Would move ...` 预览） |
| `--queue-move <路径> --to-index <下标>` | 移动队列曲目到 0 起始下标（越界自动收敛；支持 `--dry-run`） |
| `--queue-insert <路径>… --to-index <下标>` | 把曲库中对应曲目按参数顺序插入持久化队列的 0 起始下标（越界夹紧到 `[0, 队列长度]`；已在队列中的曲目跳过；保留已失效条目；打印 `Inserted N tracks into the queue at position <n+1>`；支持 `--dry-run` 仅打印预览） |
| `--queue-insert-search <查询>… --to-index <下标>` | 按共享搜索语义匹配曲库曲目（可重复查询取并集并去重；可用 `--sort-by <字段>` 排序、`--limit <N>` 截断），按顺序插入持久化队列的 0 起始下标（越界夹紧到 `[0, 队列长度]`），跳过已在队列中的曲目并保留已失效条目；打印 `Inserted N tracks into the queue at position <下标+1>`；支持 `--dry-run` 仅打印 `Would insert ...` 预览；缺少 `--to-index`、查询为空或下标为负时退出 2 |
| `--queue-reverse` | 反转队列顺序（支持 `--dry-run`） |
| `--shuffle-queue` | 随机重排持久化队列（含缺失条目，Fisher-Yates；支持 `--dry-run`） |
| `--dedupe-queue` | 移除持久化队列中的重复条目（保留首次出现顺序，含悬空 ID；支持 `--dry-run`） |
| `--queue-prune-duplicates` | 移除持久化队列中同一歌曲身份（与 `--duplicate-report` 相同的小写艺术家 / 专辑 / 标题）的各组中除音质最高条目外的副本（同音质取队列中最先出现者）；悬空 ID 与不重复条目保持原位，并清理 `queue_skipped` 中被删 ID 的跳过标记（支持 `--dry-run` 只打印 `Would remove N duplicate tracks from the queue`） |
| `--queue-playlist <名称>` | 把歌单曲目按顺序追加到队列末尾，跳过已在队列的曲目（支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--queue-playlist-insert <名称> --to-index <下标>` | 按歌单顺序取曲目（可用 `--query <查询>` 过滤、`--sort-by <字段>` 排序与 `--limit <N>` 截断），跳过已在队列中的曲目，插入持久化队列的 0 起始下标（越界夹紧到 `[0, 队列长度]`），打印 `Inserted N tracks into the queue at position <下标+1>`；支持 `--dry-run` 仅打印 `Would insert ...` 预览；未知歌单退出 1，缺少名称或 `--to-index`、下标为负或与其他队列写模式组合时退出 2 |
| `--queue-playlist-next <名称>` | 把歌单曲目中尚未入队的曲目按顺序插入队头（下一批播放；支持 `--dry-run`；可配合 `--query <查询>` 只入队匹配曲目，`--sort-by <字段>` 排序、`--limit <N>` 截断） |
| `--sort-queue --sort-by <字段>` | 按字段（`title`、`album`、`year`、`duration`、`format`、`added`、`genre`、`artist_album`）稳定排序队列中仍在曲库的条目，缺失条目保持原位置（支持 `--dry-run`） |
| `--clear-queue` | 清空持久化队列，同时清空 `queue_skipped` 跳过标记 |
| `--clear-queue-skipped` | 清除持久化队列的全部跳过标记（`queue_ids` 不变），打印 `Cleared N skip markers`；支持 `--dry-run` 只打印 `Would clear N skip markers` |
| `--queue-remove-skipped` | 从持久化队列移除仍被 `queue_skipped` 标记的条目并清空 `queue_skipped`，打印 `Removed N skipped tracks from the queue`；支持 `--dry-run` 只打印 `Would remove N skipped tracks from the queue` |

**历史与统计 / History & stats**

| 选项 | 说明 |
|------|------|
| `--history` / `--history-json` | 最近播放（默认最新在前；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--days <N>` | 与 `--history`、`--history-json`、`--top-played`、`--top-played-json`、`--scrobble-export` 或 `--scrobble-export-json` 同用：只保留最近 `N` 个 UTC 日内（今日计为第 1 天，时间戳为零或无最近播放时间的条目排除）的条目（`--top-played[-json]` 按最近播放时间筛选），再应用 `--query`、`--sort-by`、`--sort-by-field`、`--limit` 与 `--export-out` M3U 导出；`N` 须为正整数，单独使用报错（退出码 2） |
| `--top-played` / `--top-played-json` | 最常播放（默认播放次数降序；文本 / JSON；可配合 `--export-out`；`--query <查询>` 过滤、`--sort-by-field` 排序、`--limit` 截断；`--export-out` 配合 `--dry-run` 预览） |
| `--sort-by-field <字段>` | 对最近播放 / 最常播放按 `title`、`artist`、`album`、`format`、`year`、`duration`、`genre`、`rating` 稳定排序（`genre` 按曲风名大小写不敏感升序，缺失曲风排最后；`rating` 已评分从高到低、未评分排最后，`--sort-desc` 时已评分从低到高、未评分仍排最后） |
| `--limit <N>` | 仅输出 `--history` / `--top-played` 排序后，或 `--list-tracks[-json]` / `--search[-json]` / `--queue-tracks` / `--queue-json` / `--playlist-tracks[-json]` / `--export-playlist` / `--export-queue` / `--export-all-playlists` 过滤排序后的前 N 条（摘要计数与导出随截断结果） |
| `--remove-history <路径>…` | 从最近播放历史移除指定曲目（可重复；未知或不在历史中静默跳过；支持 `--dry-run`） |
| `--remove-history-search <查询>…` | 按共享搜索语义匹配曲库曲目并从最近播放历史移除其记录（可重复；可与 `--remove-history` 同用合并匹配集合；支持 `--dry-run` 仅打印 `Would remove N history entries` 预览；空查询或与其它一次性模式组合退出 2） |
| `--remove-history-playlist <名称>…` | 移除指定歌单（收藏不区分大小写）全部曲目在最近播放历史中的记录（可重复；可与路径 / 查询选择器合并去重；支持 `--dry-run`；未知歌单退出 1） |
| `--remove-stats-playlist <名称>…` | 移除指定歌单全部曲目在累计播放统计中的记录（可重复；可与路径 / 查询选择器合并去重；支持 `--dry-run`；未知歌单退出 1） |
| `--remove-play-log-playlist <名称>…` | 移除指定歌单全部曲目在追加播放日志中的记录（可重复；可与路径 / 查询选择器合并去重；支持 `--dry-run`；未知歌单退出 1） |
| `--remove-stats <路径>…` | 从累计播放统计移除指定曲目（可重复；未知或无统计静默跳过；不改播放历史；支持 `--dry-run`） |
| `--remove-stats-search <查询>…` | 按共享搜索语义匹配曲库曲目并从累计播放统计移除其记录（可重复；可与 `--remove-stats` 同用；支持 `--dry-run` 仅打印 `Would remove N play stats` 预览；空查询或与其它一次性模式组合退出 2） |
| `--remove-play-log <路径>…` | 移除指定曲目在追加播放日志中的全部记录（可重复；重复路径只计一次；未知或无日志行静默跳过；不改播放历史与累计统计；支持 `--dry-run`） |
| `--remove-play-log-search <查询>…` | 按共享搜索语义匹配曲库曲目并移除其在追加播放日志中的全部记录（可重复；可与 `--remove-play-log` 同用；支持 `--dry-run` 仅打印 `Would remove N play-log entries` 预览；空查询或与其它一次性模式组合退出 2） |
| `--clear-history` / `--clear-stats` | 清空最近播放历史 / 累计播放统计 |
| `--clear-play-log` | 清空追加播放日志（收听统计来源；支持 `--dry-run` 预览 `Would clear N play-log entries`），不影响最近播放历史与累计播放统计 |
| `--record-play <路径>…` | 为曲库中对应曲目各记录一次播放（更新最近播放历史、累计统计与播放日志，规则同 TUI 播放；可重复；未知路径退出 1 且不写入；打印 `Recorded N plays for N tracks`；支持 `--dry-run` 只打印 `Would record ...`） |
| `--record-play-search <查询>…` | 按共享搜索语义匹配曲库曲目并各记录一次播放（可重复，去重保序；可与 `--record-play` 组合；空白查询退出 2） |
| `--played-at <Unix 秒>` | `--record-play` / `--record-play-search` 的播放时间戳（缺省为当前时间；非整数或负数退出 2；缺少记录模式时退出 2） |
| `--session` / `--session-json` | 输出已保存的播放会话（上次曲目、位置、音量、播放速度 `Speed` / `speed`、快退快进步长 `Seek step` / `seek_step_ms`、音量步长 `Volume step` / `volume_step`、最近播放条数 `Recent plays limit` / `recent_plays_limit`、歌词偏移步长 `Lyrics offset step: <N>ms` / `lyrics_offset_step_ms`、播放模式、Lo-fi、队列条数、队列跳过条数 `Queue skipped: N` / `queue_skipped`、本地浏览层级 `local_view`、主题 `Theme` / `theme`、图标集 `Icon set` / `icon_set`、曲库内续播位置数量 `Resume positions: N` / `resume_positions`；文本 / JSON），只读 |
| `--scrobble-export` / `--scrobble-export-json` | 按播放时间从旧到新导出播放历史为 `艺术家<TAB>标题<TAB>专辑<TAB>时间` 记录（文本 / JSON），可配合 `--query <查询>` 过滤与 `--limit <N>` 截断，只读 |

**设置与数据 / Settings & data**

| 选项 | 说明 |
|------|------|
| `--lyrics-offset <路径> --offset-ms <毫秒>` | 设置单曲歌词偏移（±30000 毫秒；支持 `--dry-run`） |
| `--lyrics-offset-search <查询> --offset-ms <毫秒>` | 按共享搜索语义匹配曲库曲目并为每个匹配曲目保存歌词偏移（±30000 毫秒夹紧），打印 `Set lyrics offset for N tracks to <±秒>`；支持 `--dry-run` 仅打印 `Would set ...` 预览；缺少 `--offset-ms`、查询为空或与 `--lyrics-offset` 及其他一次性模式组合退出 2 |
| `--lyrics-offset-playlist <名称> --offset-ms <毫秒>` | 为指定歌单（收藏歌单不区分大小写）全部曲目保存夹紧到 ±30000 毫秒的歌词偏移，打印 `Set lyrics offset for N tracks to <带符号秒数>s`；支持 `--dry-run` 预览 `Would set ...` |
| `--lyrics-offset-add <毫秒>` | 修饰旗标：与 `--lyrics-offset` / `--lyrics-offset-search` / `--lyrics-offset-playlist` 同用时把目标偏移设为曲目当前已保存偏移加该增量（无则为 0）并夹紧到 ±30000 毫秒，而非设置 `--offset-ms`；与 `--offset-ms` 互斥；批量模式打印 `Adjusted lyrics offset for N tracks by <±秒>s`；支持 `--dry-run` |
| `--remove-lyrics-offset-search <查询>…` / `--remove-lyrics-offset-playlist <名称>…` | 删除匹配曲库曲目（查询取并集，可重复组合）已保存的歌词偏移设置，其他偏移不变；仅统计实际删除的条数，打印 `Removed N lyrics offsets`；支持 `--dry-run` 预览 `Would remove N lyrics offsets` |
| `--lyrics-export <路径>` / `--lyrics-export-json <路径>` | 导出曲目的本地歌词（同目录 `.lrc` / `Lyrics/` / `lyrics/` / `.srt` / 内嵌 USLT；同步歌词带 `[MM:SS.CC]` 前缀并应用已保存的歌词偏移（负值钳制到 0，JSON 另含 `offset_ms`），末尾 `<N> lines` / JSON 对象），只读 |
| `--list-lyrics-offsets` / `--list-lyrics-offsets-json` | 列出已保存歌词偏移（文本 / JSON，JSON 保留孤立键；可用 `--query <查询>` 按路径或 ID 过滤（每个词项匹配路径或 ID 任一）、`--sort-by path|offset|id` 排序、`--limit <N>` 截断，文本模式先跳过孤立键再截断） |
| `--list-resume-positions` / `--list-resume-positions-json` | 列出已保存的逐曲续播位置（文本 `路径<TAB>位置<TAB>时长` 与 `<N> resume positions`；JSON 数组含 `track_id`、`path`、`title`、`artist`、`position_ms`、`duration_ms`、`percent`；支持 `--query <查询>`、`--sort-by <字段>`（`path` / `position` / `percent` / `duration`）与 `--limit <N>`） |
| `--clear-resume-positions` | 清除全部已保存的续播位置并打印 `Cleared N resume positions`（支持 `--dry-run`） |
| `--clear-lyrics-offsets` / `--clear-lyrics-cache` | 清除全部歌词偏移 / 在线歌词缓存 |
| `--lyrics-cache-info` | 打印在线歌词缓存条目数与总大小（`Lyrics cache: N files, X`；空缓存为 `0 B`） |
| `--list-search-history` / `--list-search-history-json` | 列出持久化的搜索查询历史（默认最新在前；文本每条一行后打印 `<N> search history entries`，JSON 字符串数组；可用 `--query <查询>` 过滤、`--sort-by text|length` 排序、`--limit <N>` 截断），只读 |
| `--clear-search-history` | 清除持久化的搜索查询历史（设置键 `search_history`；支持 `--dry-run` 预览 `Would clear N search history entries`），不影响其他设置 |
| `--remove-search-history <查询>…` | 从持久化的搜索历史删除精确匹配（去除首尾空白）的查询（可重复；保持其余条目顺序；支持 `--dry-run` 预览 `Would remove N search history entries`） |
| `--cover-cache-info` | 打印封面缓存文件数与总大小 |
| `--clear-cover-cache` | 清空封面缓存文件（支持 `--dry-run` 预览） |
| `--get-setting <键>` / `--set-setting <键>=<值>` | 读取单个设置项 / 写入设置项（可重复；`--set-setting` 支持 `--dry-run`） |
| `--list-settings` / `--list-settings-json` | 列出全部设置（`key<TAB>value` / JSON 对象；可用 `--query <查询>` 按键或值过滤（共享搜索分词：AND 词项、双引号短语、前缀剥离）、`--sort-by key|value` 排序、`--limit <N>` 截断） |
| `--unset-setting <键>…` | 删除设置项（可重复） |
| `recent_plays_limit` 设置 | 曲目信息浮层（`i`）、`--track-info` 与 `--track-info-json` 加载的最近播放记录条数（默认 5，范围 1–20；缺失或非法值回退 5，越界按边界截断），通过 `--set-setting recent_plays_limit=<N>` 配置 |
| `--export-backup <路径>` / `--import-backup <路径>` | 导出一致性数据库快照 / 校验后整体恢复数据库（均支持 `--dry-run` 预览） |
| `--check-db` / `--check-db-json` | 运行 SQLite 完整性检查并输出摘要（文本 / JSON），损坏时退出 1 |
| `--db-orphans` / `--db-orphans-json` | 只读统计指向已删除曲目的孤儿记录（playlist_tracks、play_history、track_stats、play_log 行及 `lyrics_offset.*` 设置键），文本输出逐类计数与 `N orphan rows`（无孤儿输出 `No orphan rows`），JSON 输出五类计数与 `total` |
| `--prune-orphans` | 在一个事务内删除全部孤儿记录，打印 `Removed N orphan rows`（无孤儿打印 `No orphan rows`）；支持 `--dry-run` 只打印 `Would remove N orphan rows` |
| `--vacuum-db` | 执行 SQLite `VACUUM` 压缩数据库文件并打印 `Vacuumed database`；支持 `--dry-run` 只打印 `Would vacuum database` |

---

## 数据存储 / Data Storage

| 路径 | 内容 |
|------|------|
| `~/.local/share/music-tui/music-tui.db` | SQLite 数据库：曲库、配置、会话状态（含恢复用的播放队列 `queue_ids`） |
| `~/.cache/music-tui/covers/` | 封面图缓存（按文件路径 SHA256 命名） |
| `~/.cache/music-tui/lyrics/` | 在线歌词缓存（30 天有效） |
| `$TMPDIR/music-tui-*/` | 8-bit 转换临时文件（退出时自动清理） |

XDG 环境变量 `XDG_DATA_HOME` / `XDG_CACHE_HOME` 受支持。

### 备份与恢复

`music-tui.db` 是唯一的本地状态来源（曲库、歌单、设置、播放日志 / 统计、会话与队列）。日常维护与迁移可用一次性命令行模式完成（在退出 TUI 后运行最安全）：

- 备份一致性快照：`music-tui --export-backup ~/music-tui-$(date +%F).db`（支持 `--dry-run` 预览）
- 恢复：`music-tui --import-backup <备份路径>`（先校验再整体替换当前数据库，建议先备份当前库）
- 完整性检查：`music-tui --check-db`（失败退出码 1）；只读查看孤儿记录：`--db-orphans`；清理孤儿：`--prune-orphans`（先 `--dry-run`）；压缩数据库文件：`--vacuum-db`

完整参数与退出码见[命令行](#命令行--command-line)。

---

## 歌词 / Lyrics

播放当前曲目时会自动加载歌词，来源顺序：

1. 音频同目录的 `<文件名>.lrc`、`Lyrics/<文件名>.lrc`、`lyrics/<文件名>.lrc` 或 `<文件名>.srt`
2. 内嵌 USLT 歌词标签
3. 在线歌词（lrclib.net），结果缓存到 `~/.cache/music-tui/lyrics/`，有效期 30 天；无歌词的空结果同样缓存；可在设置面板「在线歌词 / Online lyrics」字段关闭（设置键 `lyrics_online=0`，关闭后只查本地 `.lrc`，不读取缓存也不发起在线请求）

同步歌词按时间轴逐行高亮；纯文本歌词静态显示，不参与偏移。LRC 的 `[offset:±ms]` 元数据标签按社区约定生效：正值让歌词提前、负值延后（时间戳夹紧到不小于 0，同一文件多个标签以最后一个为准，非法值视为 0），本地歌词、在线歌词与歌词导出都会应用，并与按曲目保存的偏移叠加。

- 列表视图：`[` 歌词提前一个步长（默认 0.5 秒），`]` 歌词延后一个步长（步长可在设置面板 `歌词偏移步长` 配置，范围 ±30 秒，按曲目持久化）；存在同步歌词且偏移不为 0 时，状态栏与全屏歌词标题常驻显示偏移徽标（如 `+1.5s`）
- 全屏歌词视图（`f`）：`↑/k`、`↓/j` 手动浏览，`Enter` 跳转到选中歌词行，`,` 与 `.` 为偏移等效键；手动浏览后约 5 秒自动恢复跟随播放
- `l` 切换右侧面板的播放器 / 歌词模式，`\` 折叠右侧面板

网络失败或超时按无歌词处理，不影响播放；切歌会取消上一笔未完成的在线请求。

想查看已保存的按曲目歌词偏移可运行 `music-tui --list-lyrics-offsets`（每行 `路径<TAB>毫秒<TAB>+1.5s`）或 `--list-lyrics-offsets-json`（孤立键保留 `path: null`）。

想强制重新拉取在线歌词可运行 `music-tui --clear-lyrics-cache` 清空本地歌词缓存（默认 `~/.cache/music-tui/lyrics/`，遵循 `XDG_CACHE_HOME`），打印 `Cleared N lyrics cache entries`。

---

## 8-bit 芯片模式 / 8-bit Mode

按 `b` 键时：

1. 状态栏显示 **8-bit Converting…**
2. 后台调用 `p2chip` 将当前曲目转换为芯片音乐风格 MP3（约 10–60 秒）
3. 转换完成后 1.2 秒淡出原曲、淡入 8-bit 版本，自动跳转到相同时间点
4. 状态栏显示 **8-bit**

再次按 `b` 淡出切回原曲。已转换文件缓存在临时目录，同一曲目再次按 `b` 无需重新转换。

切歌时若处于 8-bit 模式，新曲目自动触发转换。

**p2chip 参数**（设置面板 Options 栏）示例：

```
--sf2 nes --onset 0.6 --trim 0:60
--sf2 gameboy --min-note 200
```

---

## Lo-Fi 模式 / Lo-Fi Mode

`r` 键降低虚拟采样率（效果更重），`R` 键升高（效果减弱）。共 7 档（含关闭）：

| 档位 | 虚拟采样率 | 状态栏 |
|------|-----------|--------|
| 0 | off | — |
| 1 | 11.0 kHz | `11.0k` |
| 2 | 5.5 kHz | `5.5k` |
| 3 | 2.8 kHz | `2.8k` |
| 4 | 1.4 kHz | `1.4k` |
| 5 | 689 Hz | `689` |
| 6 | 344 Hz | `344` |

IIR 低通滤波器防止混叠，保持干净的降采样质感（无噪声）。

---

## 开发 / Development

构建门禁、依赖环境与提交流程见 [CONTRIBUTING.md](./CONTRIBUTING.md)；架构边界见 [ARCHITECTURE.md](./ARCHITECTURE.md)；行为规格见 `openspec/specs/`。

真实音频播放测试默认跳过；设置环境变量 `MUSIC_TUI_TEST_MP3=/path/to/track.mp3` 后运行 `go test ./internal/audio/...` 可启用。

---

## 许可证 / License

MIT，详见 [LICENSE](./LICENSE)。
