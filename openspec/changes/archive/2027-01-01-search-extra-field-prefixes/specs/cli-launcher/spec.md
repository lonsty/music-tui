## MODIFIED Requirements

### Requirement: 曲库搜索命令行

命令行 SHALL 支持 `-search <查询>` / `--search <查询>` 与 `-search-queue <查询>` / `--search-queue <查询>`，查询采用与 TUI 列表搜索相同的语义（字段前缀、多词 AND、引号短语、大小写不敏感）。应用打开本地数据库后按曲库默认排序遍历：`--search` 每首匹配曲目打印一行 `艺术家<TAB>标题<TAB>路径` 并最后打印 `Matched N tracks`（与 `--export-out <路径>` 组合时改为写出 M3U 文件，见搜索导出要求）；`--search-queue` 按同一顺序把匹配曲目追加到持久化队列末尾（跳过已在队列的 ID）并打印 `Queued N tracks`。两者均退出 0 且不启动 TUI、不初始化音频、不修改会话播放状态。空查询、两选项互斥或与除搜索导出外的任何其他一次性模式同时提供时作为参数错误退出非 0；读写数据库失败时向标准错误输出可读错误并退出非 0 且不修改队列；帮助输出列出这两个选项。

#### Scenario: 搜索并打印匹配曲目

- **WHEN** 曲库包含艺术家 A 的曲目与艺术家 B 的曲目，用户运行 `music-tui --search "s:A"`
- **THEN** 标准输出按默认排序打印艺术家 A 的每首匹配曲目（艺术家、标题、路径以 TAB 分隔）
- **AND** 最后一行打印 `Matched N tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 无匹配

- **WHEN** 查询没有匹配任何曲目
- **THEN** 标准输出只打印 `Matched 0 tracks` 且退出 0

#### Scenario: 搜索并入队

- **WHEN** 用户运行 `music-tui --search-queue "t:night"` 且匹配两首曲目
- **THEN** 两首曲目 ID 按结果顺序追加到持久化队列末尾（已有项跳过）
- **AND** 标准输出打印 `Queued N tracks` 并退出 0

#### Scenario: 查询为空或选项冲突

- **WHEN** 用户提供空查询或同时提供 `--search` 与 `--list-playlists`（或 `--search-queue` 与 `--search`）
- **THEN** 标准错误输出参数错误并退出非 0

#### Scenario: 按路径与曲目编号前缀搜索

- **WHEN** 曲库含路径 `/m/live/a.mp3` 的曲目 3/12 与另一首曲目，用户运行 `music-tui --search "p:live/ n:12"`
- **THEN** 只打印路径含 `live/` 且曲目编号含 `12` 的匹配行并打印 `Matched 1 tracks`
