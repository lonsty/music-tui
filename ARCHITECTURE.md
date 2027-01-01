# 架构说明

> Last verified: 2027-01-01
>
> 维护规则：本文只记录稳定的分层、状态所有权、不变量与扩展检查清单。不要在这里维护行为需求、文件清单、行数、逐文件说明或构建命令；需要行为契约看 `openspec/specs/`，需要提交门禁看 `CONTRIBUTING.md`。修改包边界、持久化结构、TUI 状态所有权或并发模型时，必须同步更新本文。

## 1. 分层与依赖方向

```text
cmd/music-tui
      │
      ▼
internal/tui ──► internal/audio
      │              │
      ├──► internal/store
      ├──► internal/library
      └──► internal/lyrics ──► internal/lyrics/online
```

- 依赖只能向下，不允许反向导入；`library` 是最底层的数据模型。
- `store` 负责所有 SQL。TUI 渲染路径不得直接查询数据库。
- `audio` 通过 `StreamSource` 接受本地文件；在线音源接入时实现该接口，不经过已删除的空 provider 抽象。
- `lyrics` 通过 `Provider` 接口组合本地 `.lrc` 与在线缓存。
- `cmd/music-tui` 的一次性命令行模式只经 `store.Store`、`library`、`lyrics` 读写数据，直接打印结果后退出；不进入 Bubble Tea 事件循环、不初始化 `audio`，因此不依赖 TUI 状态机。
- `cmd/music-tui` 的源码按领域分文件（`cli_args.go` 参数解析、`cli_library.go` / `cli_playlist.go` / `cli_queue.go` / `cli_history.go` / `cli_stats.go` / `cli_lyrics.go` / `cli_data.go` 等一次性模式、`main.go` 入口）；同属 `package main`，文件之间不形成子包边界。

## 2. TUI 状态模型

`tui.App` 是唯一的根模型，按领域嵌入状态组：

| 状态组 | 负责 |
|--------|------|
| `PlaybackState` | 当前曲目、音量、播放模式、Lo-Fi 档位 |
| `LibraryState` | 曲库、过滤索引、分组缓存、浏览视图、下钻 |
| `ChipState` | 8-bit 转换状态与临时目录 |
| `LyricsState` | 歌词行、当前高亮、浏览游标、时间偏移 |
| `PlaylistState` | 歌单列表、曲目列表、输入模式、撤销状态 |
| `OverlayState` | “加入歌单”浮层与内联添加曲目面板的临时状态 |
| `QueueState` | 临时播放队列 |
| `RecentState` | 最近播放浮层：历史快照、排序、过滤与撤销 |
| `TopPlayedState` | 最常播放浮层：累计统计快照、排序、过滤与撤销 |
| `DuplicatesState` | 重复曲目报告浮层：打开时由内存曲库计算的重复组与过滤 |
| `ListeningStatsState` | 收听统计浮层：播放日志与曲库快照、过滤查询与重算后的聚合 |

关键不变量：

- `tracks` 是曲库唯一真相；`filteredIdxs` 是它的位置索引表。
- `posByID` 是 `filteredIdxs` 的 ID → 位置缓存，两者必须同时重建。
- 任何改动 `filteredIdxs` 的路径都必须调用 `rebuildFilteredPos()`。
- `trackPosByID` 是 `tracks` 的 ID → 位置缓存；替换 `tracks` 时必须重建。
- 空查询且无格式偏好时，`filteredIdxs` 直接引用 `identityIdxs`；该表只读。
- 分组缓存（`albumGroups`、`artistGroups`）在 `tracks` 或格式偏好变化时标记为脏，首次读取时重建，渲染只读。
- Local 与歌单曲目层级共用 `TrackListContext` 引擎；差异只放在 context 回调里。
- 浮层的数据快照（历史、统计、重复组、播放日志）存放在各自嵌入的状态组里，打开时加载，关闭浮层时丢弃或重置，不跨浮层复用。

## 3. 事件与并发

- Bubble Tea 的 `Update` 是唯一允许写入 `App` 状态的地方。`tea.Cmd` 只计算目标值并以消息返回，不直接改字段。
- `tea.Cmd` 的 goroutine 只允许访问线程安全的播放器、网络客户端和只读配置；结果通过消息回到 `Update`。
- 语言与图标集是进程级全局状态，通过原子快照发布；`View` 与 `Update` 可并发读取。
- 曲库扫描最多同时运行一个：`scanCancel` 取消在途任务，`loading` 阻止重入；退出时取消。
- 切歌或搜索时会取消上一笔网络请求（`netCancel`），避免旧响应污染新状态。
- `tickMsg` 每 500ms 驱动进度、跑马灯和歌词高亮；所有时间相关状态以它为准。
- 每次渲染在入口取一次播放位置/时长/状态快照，渲染函数不再重复进入播放器锁。

## 4. 持久化

- SQLite 位于 XDG 数据目录；schema 迁移集中在 `internal/store/db.go` 的单个迁移表。
- 新增字段/表一律追加迁移，不修改已发布的迁移。
- 用户配置、会话和按曲目歌词偏移存在 `settings` 表，键名集中在 `settings_keys.go`。一次性 CLI 模式的批量读写（设置、队列、歌词偏移）也只经 `store.Store` 方法完成，不在命令行层拼 SQL。
- 歌单顺序存于 `playlist_tracks.position`，排序/插入必须在一个事务内重写位置。
- 播放队列以 `queue_ids`（曲目 ID 的 JSON 数组）存在 `settings` 表，退出时保存、启动时恢复并跳过已不在曲库的曲目。

## 5. 扩展检查清单

- **新增音频格式**：同时更新 `library/formats.go` 白名单与 `audio/source.go` 解码器注册。
- **新增 Tab**：`tabID` 只能追加，不能重排；持久化的 `last_active_tab` 依赖数值稳定。
- **新增浮层**：在 `keymap.go` 注册表中为该 scope 声明绑定；按键分发、渲染分发、状态栏 / footer / 帮助浮层 / README 表格均由注册表生成，无需手工同步多条优先级链。
- **新增设置项**：加 `store.Key*`、双语 i18n、`NewApp` 恢复逻辑和设置面板布局计划。
- **新增用户文案**：必须同时写入 `i18n.go` 的中英文表，禁止在渲染/状态代码里写字面量；`TestTranslationKeysCoverage` 检查缺失与空翻译。
- **修改键位**：物理键只在 `internal/tui/keymap.go` 注册表定义；改键后运行 `go generate ./...` 回填 `README.md` 的生成块，并重生成 `internal/tui/testdata/golden/*.golden`。
- **新增后台任务**：返回 `tea.Msg`，不要在 goroutine 里改 `App` 字段。
- **新增 CLI 一次性模式**：在 `cmd/music-tui/cli_args.go` 注册旗标与 `cliArgs` 字段（实现放在对应领域的 `cli_*.go` 文件）；真正的一次性模式计入 `modeCount`（修饰旗标如 `--export-out`、`--sort-by-field`、`--dry-run` 不计入），在互斥 `switch` 中给出明确错误文案；帮助文本归入既有六个分组之一；`--xxx-json` 与文本变体共享同一查询 / 排序函数；破坏性操作支持 `--dry-run` 且先做与真实执行相同的校验；行为契约写入 `cli-launcher` spec，并同步 `README.md` 命令行表与 `TestHelpIsGroupedAndComplete`。

## 6. 门禁与验证

构建、测试、vet、race 与 OpenSpec 校验命令统一维护在 `CONTRIBUTING.md`。

## 7. 非目标

- 不追求录音室级无缝播放（gapless）；当前只保证控制流连续。
- 不支持鼠标拖拽与文本框式拖选；鼠标用于滚轮滚动与左键点击可见行 / 歌词行 / 进度条 / 标签栏（行为契约见 `openspec/specs/keybinding-system/`），原生文本选择保留终端自身方式（如 Shift+拖选）。
- 不把 `internal/tui` 拆成微服务式模块；共享引擎优先于抽象层。
