## ADDED Requirements

### Requirement: 曲目评分命令行

命令行 SHALL 支持 `--stars <0-5>` 配合 `--rate <路径>`（可重复）、`--rate-search <查询>`（可重复）或 `--rate-playlist <名称>` 把匹配曲库曲目的评分设为指定整数，并支持 `--clear-ratings` 把全部评分归零。文本输出 `Rated N tracks`（N 为评分发生变化的曲目数，`--clear-ratings` 输出 `Cleared N ratings`），`--dry-run` 输出 `Would rate N tracks` / `Would clear N ratings` 且不写入；评分与清除 SHALL NOT 修改歌单、播放历史或统计。缺少 `--stars`、越界星级、空白查询、未知歌单、与其他一次性模式混用 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 按路径设置星级

- **WHEN** 曲库含 `/m/a.mp3` 且评分为 0，用户运行 `music-tui --rate /m/a.mp3 --stars 4`
- **THEN** 该曲目评分变为 4，输出 `Rated 1 tracks` 并退出 0
- **AND** 再次运行相同命令输出 `Rated 0 tracks`

#### Scenario: 按查询与歌单批量评分

- **WHEN** 歌单 Road 含两首未评分曲目且用户运行 `music-tui --rate-playlist Road --stars 5`
- **THEN** 两首曲目评分变为 5 并输出 `Rated 2 tracks`

#### Scenario: 预览与清除

- **WHEN** 存在已评分曲目且用户运行 `music-tui --clear-ratings --dry-run`
- **THEN** 输出 `Would clear N ratings` 且评分保持不变
- **WHEN** 用户运行 `music-tui --clear-ratings`
- **THEN** 所有评分变为 0 并输出 `Cleared N ratings`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--rate /m/a.mp3` 未给 `--stars`、`--stars 6`、`--rate-search " "`、`--rate-playlist Missing --stars 2` 或 `--rate /m/a.mp3 --stars 2 --stats`
- **THEN** 输出可读错误并以退出码 2 退出

### Requirement: 命令行评分排序字段

命令行所有接受 `--sort-by` 的一次性排序与导出模式 SHALL 额外接受字段 `rating`：已评分曲目按评分从高到低排序，未评分曲目排在最后，评分相同回退默认艺术家 / 专辑顺序；配合 `--sort-desc` 时已评分曲目按评分从低到高排序、未评分曲目仍排在最后。帮助文本与补全候选 SHALL 列出 `rating`。

#### Scenario: 按评分排序歌单

- **WHEN** 歌单 Road 含 4 星的 A 与未评分的 B，用户运行 `music-tui --sort-playlist Road --sort-by rating`
- **THEN** 歌单曲目重排为 A、B 并打印 `Sorted 2 tracks in Road by rating`

#### Scenario: 搜索列表按评分倒序

- **WHEN** 曲库含 2 星的 A、5 星的 B，用户运行 `music-tui --list-tracks --sort-by rating --sort-desc`
- **THEN** 输出顺序为 A、B

## MODIFIED Requirements

### Requirement: 单曲信息命令行

命令行 SHALL 支持 `--track-info <路径>`：按清理后的路径查找首个匹配曲目并逐行打印 `标签: 值`，标签依次为 `Title`、`Artist`、`Album artist`、`Album`、`Year`、`Track`、`Genre`、`Format`、`Duration`、`Size`、`Audio`、`Rating`、`ID`、`Path`、`Added`、`Play count`、`Last played`、`First played`、`Recent plays`、`Playlists`；未知值为空。时间字段为 UTC RFC3339；`Rating` 为 `N/5`（未评分为 `0/5`）；`Recent plays` 为最多 5 条最近播放时间以 `, ` 连接、最新在前；`Playlists` 为所属歌单名按歌单列表顺序（收藏在前）以 `, ` 连接。路径为空白或与其他一次性模式同用时退出 2；路径不在曲库时输出可读错误并退出 1；不启动 TUI。

#### Scenario: 打印曲目信息文本

- **WHEN** 曲库含路径 `/m/a.mp3` 的曲目（艺术家 X、标题 Alpha、时长 125 秒、MP3、44100 Hz 立体声 16-bit、大小 1 MiB），用户运行 `music-tui --track-info /m/a.mp3`
- **THEN** 标准输出包含 `Title: Alpha`、`Artist: X`、`Format: MP3`、`Duration: 0:02:05`、`Size: 1 MB` 与 `Audio: 44.1 kHz · Stereo · 16-bit`
- **AND** 包含 `Path: /m/a.mp3` 并以 0 退出

#### Scenario: 打印首播与最近播放行

- **WHEN** 曲目在播放日志中有两条不同时间戳的播放记录且用户运行 `--track-info /m/a.mp3`
- **THEN** `First played:` 为最早记录时间、`Recent plays:` 为最新时间在前并以 `, ` 连接的两条记录
- **WHEN** 曲目没有播放日志记录
- **THEN** `First played:` 与 `Recent plays:` 均为空值行

#### Scenario: 打印所属歌单

- **WHEN** 曲目同时属于歌单 `Late Night` 与 `Favorites` 且用户运行 `--track-info /m/a.mp3`
- **THEN** 输出行 `Playlists: Favorites, Late Night`
- **WHEN** 曲目不属于任何歌单
- **THEN** 输出行 `Playlists: `

#### Scenario: 打印评分行

- **WHEN** 曲目评分为 4 且用户运行 `--track-info /m/a.mp3`
- **THEN** 输出行 `Rating: 4/5`
- **WHEN** 曲目未评分
- **THEN** 输出行 `Rating: 0/5`

#### Scenario: 未知路径与参数错误

- **WHEN** 路径不在曲库时运行 `--track-info /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 路径为空白或同时传入 `--track-info` 与 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 曲目信息 JSON 命令行

命令行 SHALL 支持 `--track-info-json <路径>`：打开本地数据库后按清理后的路径查找首个匹配曲目并输出单个 JSON 对象，含 `id`、`artist`、`album_artist`、`title`、`album`、`year`、`track_number`、`genre`、`path`、`format`（未知为 `Unknown`）、`duration_ms`、`size_bytes`、`sample_rate`、`channels`、`bits_per_sample`、`rating`、`added_at`、`play_count`、`last_played_at`、`first_played_at`、`recent_plays` 与 `playlists`（包含该曲目的歌单名数组，按歌单列表顺序收藏在前，无歌单时为 `[]`；时间字段为 UTC RFC3339 或 `null`）。路径为空白或与其他一次性模式同用时以退出码 2 退出；路径不在曲库时向标准错误输出可读错误并以 1 退出；不启动 TUI。

#### Scenario: 输出曲目信息 JSON

- **WHEN** 同一曲目且用户运行 `music-tui --track-info-json /m/a.mp3`
- **THEN** 输出可解析的 JSON 对象且 `id` 为曲目 ID、`duration_ms` 为 125000、`size_bytes` 为 1048576、`sample_rate` 为 44100、`channels` 为 2、`bits_per_sample` 为 16
- **AND** 未播放过的曲目 `play_count` 为 0 且 `last_played_at` 为 `null`

#### Scenario: 输出播放历史字段

- **WHEN** 曲目在播放日志中有播放记录且用户运行 `--track-info-json /m/a.mp3`
- **THEN** `first_played_at` 为最早记录时间且 `recent_plays` 为非空时间戳数组且最新在前
- **WHEN** 曲目没有播放日志记录
- **THEN** `first_played_at` 为 `null` 且 `recent_plays` 为空数组 `[]`

#### Scenario: 输出所属歌单字段

- **WHEN** 曲目属于歌单 `Late Night` 与 `Favorites` 且用户运行 `--track-info-json /m/a.mp3`
- **THEN** `playlists` 为 `["Favorites","Late Night"]`
- **WHEN** 曲目不属于任何歌单
- **THEN** `playlists` 为空数组 `[]`

#### Scenario: 输出评分字段

- **WHEN** 曲目评分为 4 且用户运行 `--track-info-json /m/a.mp3`
- **THEN** `rating` 为 4
- **WHEN** 曲目未评分
- **THEN** `rating` 为 0

#### Scenario: 未知路径与参数错误

- **WHEN** 路径不在曲库时运行 `--track-info /m/missing.mp3` 或 `--track-info-json /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 路径为空白或同时传入 `--track-info` 与 `--stats`、`--track-info-json` 与 `--track-info`
- **THEN** 以 2 退出并输出可读错误
