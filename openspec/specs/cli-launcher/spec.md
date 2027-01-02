# cli-launcher Specification

## Purpose

定义 music-tui 命令行入口的启动参数处理：版本输出、帮助输出与位置参数语义，使安装者与脚本可以确认版本和用法，同时保持现有的音乐目录参数行为。

## Requirements

### Requirement: 版本输出

命令行 SHALL 支持 `-version`、`--version` 与 `-v` 参数，输出程序版本号后退出 0，且 SHALL NOT 启动 TUI、创建数据库或播放音频。版本号 SHALL 优先取构建时注入的版本字符串；未注入时 SHALL 尝试取 Go 模块构建信息中的版本；两者都不可用时 SHALL 输出 `dev`。

#### Scenario: 输出版本号

- **WHEN** 用户运行 `music-tui --version`
- **THEN** 进程输出包含当前版本号的一行文本
- **AND** 退出码为 0
- **AND** 不进入 TUI 界面

#### Scenario: 未注入版本

- **WHEN** 构建时未注入版本但模块构建信息包含版本号（如 `go install ...@v1.2.3`）
- **THEN** `--version` 输出该模块版本

#### Scenario: 未注入版本且无构建信息

- **WHEN** 二进制未注入版本号且构建信息没有模块版本
- **THEN** 输出 `dev`

### Requirement: 帮助输出

命令行 SHALL 支持 `-h` 与 `--help`，打印用法与全部受支持选项的说明后以退出码 0 退出，且 SHALL NOT 打开数据库或启动 TUI。帮助输出 SHALL 以 `Usage: music-tui [music-dir]` 开头，选项按主题分组（General、Library、Playlists、Play queue、History & stats、Settings & data），每组以主题行开始、组间空一行，并 SHALL 列出全部受支持的命令行选项及其说明。

#### Scenario: 输出帮助

- **WHEN** 用户运行 `music-tui --help` 或 `music-tui -h`
- **THEN** 输出用法说明并列出全部选项
- **AND** 退出码为 0

#### Scenario: 选项按主题分组

- **WHEN** 用户运行 `music-tui --help`
- **THEN** 输出包含 `General:`、`Library:`、`Playlists:`、`Play queue:`、`History & stats:` 与 `Settings & data:` 分组标题
- **AND** 每个选项出现在其对应分组下

### Requirement: 位置参数语义

除版本与帮助选项外，首个位置参数 SHALL 作为首次启动时的音乐目录；未提供位置参数且无持久化目录时 SHALL 回退到 `~/Music`（存在时）或当前目录。未知选项 SHALL 作为错误处理并输出可读提示后退出非 0。

#### Scenario: 指定音乐目录

- **WHEN** 用户运行 `music-tui ~/Music`
- **THEN** 首次启动使用该目录作为音乐目录

#### Scenario: 未知选项

- **WHEN** 用户运行 `music-tui --unknown-flag`
- **THEN** 输出可读错误并退出非 0
- **AND** 不启动 TUI

### Requirement: 歌单导出命令行

命令行 SHALL 支持 `-export-playlist <名称>` / `--export-playlist <名称>` 与可选的 `-export-out <路径>` / `--export-out <路径>`：提供歌单名称时，应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），把该歌单导出为 M3U 文件到指定路径（未指定时使用数据目录 `exports/<安全化歌单名>.m3u`），向标准输出打印包含曲目数与导出路径的一行摘要后退出 0；歌单不存在或写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；未提供 `-export-playlist` 却提供 `-export-out` SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 导出到指定路径

- **WHEN** 用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u`
- **THEN** `/tmp/road.m3u` 写出该歌单的 M3U 内容
- **AND** 标准输出打印摘要并退出 0
- **AND** 不启动 TUI

#### Scenario: 歌单不存在

- **WHEN** 用户运行 `music-tui --export-playlist Missing`
- **THEN** 标准错误输出可读错误
- **AND** 退出码非 0

#### Scenario: 缺少歌单名称

- **WHEN** 用户只提供 `--export-out /tmp/x.m3u`（未同时提供 `--export-playlist` 或 `--search`）
- **THEN** 输出参数错误并退出非 0

#### Scenario: 导出收藏歌单

- **WHEN** 用户运行 `music-tui --export-playlist favorites`
- **THEN** 导出内置收藏歌单的内容

### Requirement: 歌单导入命令行

命令行 SHALL 支持 `-import-playlist <m3u 路径>` / `--import-playlist <m3u 路径>` 与可选的 `-import-name <名称>` / `--import-name <名称>`：提供 M3U 路径时，应用 SHALL 在打开本地数据库后解析该文件、按曲库匹配曲目并创建新歌单（未指定名称时 SHALL 使用 M3U 文件基名去掉扩展名作为名称，同名歌单自动追加数字后缀；名称不区分大小写等于保留名 `favorites` 时 SHALL 以 ` (2)` 后缀避免与内置收藏同名），向标准输出打印包含命中曲目数与歌单名的摘要后退出 0；文件不存在、无法解析或缺失必要参数时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；仅提供 `-import-name` 而无 `-import-playlist` SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 导入并退出

- **WHEN** 用户运行 `music-tui --import-playlist /tmp/mix.m3u`
- **THEN** 创建名为 `mix` 的歌单并写入匹配曲目
- **AND** 标准输出打印摘要并退出 0
- **AND** 不启动 TUI

#### Scenario: 自定义名称

- **WHEN** 用户提供 `--import-name Road`
- **THEN** 新歌单使用名称 `Road`（重名时追加数字后缀）

#### Scenario: 文件不存在

- **WHEN** 用户提供不存在的 M3U 路径
- **THEN** 标准错误输出可读错误并退出非 0

#### Scenario: 缺少导入路径

- **WHEN** 用户只提供 `--import-name X`
- **THEN** 输出参数错误并退出非 0

#### Scenario: 保留名导入

- **WHEN** 导入名称为 `favorites` 且内置收藏歌单存在
- **THEN** 新歌单命名为 `favorites (2)`，内置收藏歌单保持不变

### Requirement: 歌单列表命令行

命令行 SHALL 支持 `-list-playlists` / `--list-playlists`：应用 SHALL 在打开本地数据库后按歌单显示顺序（内置收藏在前，其后为手动顺序）向标准输出为每个歌单打印一行 `名称<TAB>曲目数`，然后退出 0；曲目数 SHALL 只统计仍存在于曲库中的曲目。空歌单列表 SHALL 不输出任何行并退出 0。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；与 `--export-playlist` 或 `--import-playlist` 同时提供时 SHALL 作为参数错误退出非 0；读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 列出歌单

- **WHEN** 数据库中存在收藏、两个歌单且用户运行 `music-tui --list-playlists`
- **THEN** 标准输出按显示顺序每行打印 `名称<TAB>曲目数`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空歌单列表

- **WHEN** 除收藏外没有任何歌单
- **THEN** 只输出收藏一行（若存在）且退出 0

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--list-playlists` 与 `--export-playlist Road`
- **THEN** 输出参数错误并退出非 0

### Requirement: 队列预置命令行

命令行 SHALL 支持可重复的 `-queue <路径>` / `--queue <路径>`：应用 SHALL 在打开本地数据库后，把每个给定路径在现有曲库中按路径（清理后的绝对/相对形式一致比较）匹配曲目，并把匹配到的曲目 ID 按参数顺序追加到持久化播放队列末尾，已存在于队列的 ID SHALL 跳过且不改动其原有顺序；成功时向标准输出打印包含新增数量的摘要（`Queued N tracks`）并退出 0。路径不在曲库或不是受支持的音频文件时 SHALL 向标准错误输出可读错误并退出非 0，且 SHALL NOT 修改持久化队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改会话中最后播放曲目；与 `--export-playlist`、`--import-playlist` 或 `--list-playlists` 同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 预置队列

- **WHEN** 曲库包含路径 `/m/a.mp3` 与 `/m/b.mp3` 且用户运行 `music-tui --queue /m/a.mp3 --queue /m/b.mp3`
- **THEN** 持久化队列末尾追加这两个曲目 ID，顺序与参数一致
- **AND** 标准输出打印 `Queued 2 tracks` 并退出 0
- **AND** 不启动 TUI

#### Scenario: 跳过已在队列中的曲目

- **WHEN** 持久化队列已包含 `/m/a.mp3` 的曲目且再次运行 `--queue /m/a.mp3 --queue /m/b.mp3`
- **THEN** 只追加 `/m/b.mp3` 且摘要计数为 1

#### Scenario: 路径不在曲库

- **WHEN** 用户提供不在曲库中的路径或缺少 `--queue` 的参数
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 持久化队列保持不变

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--queue` 与 `--list-playlists` 或 `--export-playlist`
- **THEN** 输出参数错误并退出非 0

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

### Requirement: 曲库统计命令行

命令行 SHALL 支持 `-stats` / `--stats`：应用 SHALL 在打开本地数据库后向标准输出打印曲库统计：`Tracks: N`；`Total duration: H:MM:SS`（小时不补零，分钟与秒两位）；`Formats: <格式> <数量>[, ...]`（按格式名升序，缺失格式记为 `Unknown`，无曲目时为 `-`）；`Playlists: N`（不含内置收藏）；`Play history entries: N`。打印后退出 0，且 SHALL NOT 启动 TUI、初始化音频或修改任何数据。读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0。与任何其他一次性模式同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 输出曲库统计

- **WHEN** 曲库含 3 首曲目（两首 MP3、一首 FLAC，总时长 2 小时 2 分 3 秒）、1 个自建歌单与 2 条播放历史，用户运行 `music-tui --stats`
- **THEN** 标准输出依次包含 `Tracks: 3`、`Total duration: 2:02:03`、`Formats: FLAC 1, MP3 2`、`Playlists: 1`、`Play history entries: 2`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空曲库统计

- **WHEN** 曲库没有任何曲目
- **THEN** 输出 `Tracks: 0`、`Total duration: 0:00:00`、`Formats: -`
- **AND** 退出码为 0

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--stats` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 队列导出命令行

命令行 SHALL 支持 `-export-queue <路径>` / `--export-queue <路径>`：应用 SHALL 在打开本地数据库后把持久化播放队列中仍存在于曲库的曲目按队列顺序写出扩展 M3U 文件（`#EXTM3U` 头与每首的 `#EXTINF` 行，复用歌单导出格式），缺失曲目跳过；向标准输出打印 `Exported N tracks to <路径>` 并退出 0。队列为空时 SHALL 写出仅含 `#EXTM3U` 头的文件、打印 `Exported 0 tracks to <路径>` 并退出 0。路径缺失或为空白、与任何其他一次性模式同时提供时 SHALL 作为参数错误输出可读提示并退出非 0；写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改持久化队列。帮助输出 SHALL 列出该选项。

#### Scenario: 导出播放队列

- **WHEN** 持久化队列含曲目 A、B 且用户运行 `music-tui --export-queue /tmp/q.m3u`
- **THEN** `/tmp/q.m3u` 按队列顺序写出 A、B 的 M3U 内容
- **AND** 标准输出打印 `Exported 2 tracks to /tmp/q.m3u` 并退出 0

#### Scenario: 跳过缺失曲目与空队列

- **WHEN** 队列包含已从曲库删除的曲目 ID，或队列为空
- **THEN** 缺失曲目被跳过且摘要计数只含实际写出的曲目
- **AND** 空队列写出仅含 `#EXTM3U` 头的文件并退出 0

#### Scenario: 缺少路径或模式冲突

- **WHEN** 用户只提供 `--export-queue` 而不带路径，或同时提供 `--export-queue /tmp/q.m3u` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 搜索导出命令行

`--search <查询>` 与 `--export-out <路径>` 同时提供时，应用 SHALL 把匹配该查询的曲目按曲库默认排序写出为扩展 M3U 文件（`#EXTM3U` 头与每首的 `#EXTINF` 行，与歌单导出格式一致，原子写），向标准输出打印 `Exported N tracks to <路径>` 并退出 0；无匹配时 SHALL 写出仅含 `#EXTM3U` 头的文件并同样退出 0。写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改曲库与歌单。`--export-out` 未配合 `--export-playlist` 或 `--search`、`--search` 与 `--search-queue` 或 `--export-playlist` 同时提供时 SHALL 作为参数错误退出非 0。

#### Scenario: 导出搜索结果

- **WHEN** 曲库含艺术家 A 与艺术家 B 的曲目，用户运行 `music-tui --search "s:A" --export-out /tmp/a.m3u`
- **THEN** `/tmp/a.m3u` 按曲库默认顺序写出艺术家 A 的匹配曲目
- **AND** 标准输出打印 `Exported N tracks to /tmp/a.m3u` 并退出 0

#### Scenario: 无匹配导出空歌单文件

- **WHEN** 查询没有任何匹配曲目且提供了 `--export-out`
- **THEN** 目标文件只含 `#EXTM3U` 头行且退出 0

#### Scenario: 缺少导出目标时仍为输出模式

- **WHEN** 用户只提供 `--search "s:A"` 而未提供 `--export-out`
- **THEN** 仍按打印匹配曲目与 `Matched N tracks` 的模式运行并退出 0

### Requirement: 歌单重命名命令行

命令行 SHALL 支持 `-rename-playlist <名称>` / `--rename-playlist <名称>` 与 `-rename-to <新名称>` / `--rename-to <新名称>`：应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），把该歌单重命名为去除首尾空白后的新名称并持久化，向标准输出打印 `Renamed <旧名> to <新名>` 后退出 0。只提供 `--rename-to` 而无 `--rename-playlist`、任一名称缺失或为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在、目标为保留名或被其他歌单占用、或尝试重命名内置收藏歌单时 SHALL 输出可读错误并以非 0 退出且不修改数据。配合 `--dry-run` 时 SHALL 执行同样校验，仅在校验通过后打印 `Would rename <旧名> to <新名>` 并退出 0。该模式 SHALL NOT 启动 TUI 或初始化音频。帮助输出 SHALL 列出这两个选项。

#### Scenario: 重命名歌单

- **WHEN** 数据库中存在歌单 Road 且用户运行 `music-tui --rename-playlist Road --rename-to Highway`
- **THEN** 歌单以名称 Highway 持久化（曲目与顺序不变）
- **AND** 标准输出打印 `Renamed Road to Highway` 并退出 0

#### Scenario: 歌单不存在或拒绝收藏

- **WHEN** 用户重命名不存在的歌单，或重命名 `favorites`
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 任何歌单都不被修改

#### Scenario: 目标名称冲突与空白

- **WHEN** 已存在歌单 Highway 且用户运行 `music-tui --rename-playlist Road --rename-to " Highway "`
- **THEN** 标准错误输出可读错误并以 1 退出
- **AND** 两个歌单名称均保持不变
- **WHEN** 用户运行同一命令加上 `--dry-run`
- **THEN** 同样以 1 退出且不打印 `Would rename`

#### Scenario: 缺少旧名称或新名称

- **WHEN** 用户只提供 `--rename-to X` 或提供的名称为空白
- **THEN** 输出参数错误并退出非 0

### Requirement: 歌单删除命令行

命令行 SHALL 支持 `-delete-playlist <名称>` / `--delete-playlist <名称>`：应用 SHALL 在打开本地数据库后按名称查找歌单（名称 `favorites` 或本地化收藏名对应内置收藏歌单），删除该歌单及其曲目关联，向标准输出打印 `Deleted playlist <名称>` 后退出 0。名称为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或为内置收藏歌单时 SHALL 向标准错误输出可读错误并退出非 0 且不修改数据。该模式 SHALL NOT 启动 TUI 或初始化音频。帮助输出 SHALL 列出该选项。

#### Scenario: 删除歌单

- **WHEN** 数据库中存在歌单 Road 且用户运行 `music-tui --delete-playlist Road`
- **THEN** 歌单 Road 及其曲目关联被删除
- **AND** 标准输出打印 `Deleted playlist Road` 并退出 0

#### Scenario: 删除不存在或收藏歌单

- **WHEN** 用户删除不存在的歌单或 `favorites`
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 歌单数据保持不变

#### Scenario: 名称为空或模式冲突

- **WHEN** 用户提供空白名称或同时提供 `--delete-playlist Road` 与 `--list-playlists`
- **THEN** 输出参数错误并退出非 0

### Requirement: 队列导入命令行

命令行 SHALL 支持 `-import-queue <m3u 路径>` / `--import-queue <m3u 路径>`：应用 SHALL 在打开本地数据库后解析该 M3U 文件（相对路径条目按文件所在目录解析，重复路径去重），把能匹配到现有曲库曲目（清理后的路径一致比较）的曲目 ID 按 M3U 顺序追加到持久化播放队列末尾，已存在于队列的 ID SHALL 跳过且不改动其原有顺序；向标准输出打印 `Queued N tracks` 后退出 0。未匹配到任何曲库曲目的路径 SHALL 静默跳过；文件不存在或解析失败时 SHALL 向标准错误输出可读错误并退出非 0 且 SHALL NOT 修改持久化队列。路径缺失或为空白、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改会话中最后播放曲目。帮助输出 SHALL 列出该选项。

#### Scenario: 从 M3U 恢复队列

- **WHEN** 曲库包含 `/m/a.mp3` 与 `/m/b.mp3`，用户导出队列后清空队列，再运行 `music-tui --import-queue /tmp/q.m3u`
- **THEN** 持久化队列按 M3U 中的路径顺序重新追加匹配曲目
- **AND** 标准输出打印 `Queued 2 tracks` 并退出 0

#### Scenario: 跳过已在队列与未知路径

- **WHEN** 队列已含 `/m/a.mp3` 且 M3U 还列出 `/m/missing.mp3` 与 `/m/b.mp3`
- **THEN** 只追加 `/m/b.mp3`，未知路径被跳过且计数为 1

#### Scenario: 文件不存在或缺少路径

- **WHEN** 用户提供不存在的 M3U 路径，或只提供 `--import-queue` 而不带路径
- **THEN** 标准错误输出可读错误或参数错误并退出非 0
- **AND** 持久化队列保持不变

### Requirement: 曲库同步命令行

命令行 SHALL 支持 `-sync` / `--sync`：应用 SHALL 在打开本地数据库后执行与 TUI 启动相同的增量曲库同步：同步目录取首个位置参数（提供时）否则取已保存的音乐目录，两者皆无时回退默认音乐目录并保存。同步完成后 SHALL 读取曲库总数并向标准输出打印 `Synced N tracks (A added, U updated, D removed)` 后退出 0；同步过程中遇到非致命解析错误 SHALL 继续扫描并在标准错误输出可读警告。音乐目录不存在、不是目录或读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0 且不删除任何曲目。该模式 SHALL NOT 启动 TUI 或初始化音频；与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 同步空目录并退出

- **WHEN** 音乐目录存在且为空，用户运行 `music-tui --sync <目录>`
- **THEN** 标准输出打印 `Synced 0 tracks (0 added, 0 updated, 0 removed)` 并退出 0
- **AND** 不启动 TUI

#### Scenario: 增量移除已删除文件

- **WHEN** 数据库中有曲目指向已从磁盘删除的文件，用户运行 `music-tui --sync <目录>`
- **THEN** 该曲目被移除且摘要中的 removed 计数为 1

#### Scenario: 音乐目录不存在

- **WHEN** 指定的音乐目录不存在或不是目录
- **THEN** 标准错误输出可读错误并退出非 0
- **AND** 曲库数据保持不变

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--sync` 与 `--list-playlists`
- **THEN** 输出参数错误并退出非 0

### Requirement: 歌单曲目列出命令行

命令行 SHALL 支持 `-playlist-tracks <名称>` / `--playlist-tracks <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），按歌单顺序为每首曲目打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空时回退专辑艺术家），最后打印 `<N> tracks` 后退出 0；空歌单只打印 `0 tracks`。名称为空白、歌单不存在时 SHALL 输出可读错误并退出非 0；与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 列出歌单曲目

- **WHEN** 歌单 Road 含曲目 A（艺术家 X）与曲目 B（艺术家 Y），用户运行 `music-tui --playlist-tracks Road`
- **THEN** 标准输出依次打印 `X<TAB>标题A<TAB>路径A`、`Y<TAB>标题B<TAB>路径B` 与 `2 tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空歌单或无此歌单

- **WHEN** 歌单为空时运行 `--playlist-tracks Road`，或歌单不存在
- **THEN** 空歌单只打印 `0 tracks` 并退出 0；不存在时标准错误输出可读错误并退出非 0

### Requirement: 歌单曲目增删命令行

命令行 SHALL 支持 `-playlist-add <名称>` / `--playlist-add <名称>` 与 `-playlist-remove <名称>` / `--playlist-remove <名称>`，两者均配合可重复的 `-track <路径>` / `--track <路径>`（清理后路径与曲库一致比较）。`--playlist-add` SHALL 把匹配曲目按参数顺序追加到歌单末尾（已在歌单中的跳过）并打印 `Added N tracks to <名称>`；`--playlist-remove` SHALL 移除匹配曲目（已不在歌单的跳过）并打印 `Removed N tracks from <名称>`，均退出 0。任一路径为空、不受支持或不在曲库时 SHALL 输出可读错误并退出非 0 且 SHALL NOT 修改歌单。名称为空白、未提供 `--track`、`--track` 未配合这两个选项之一或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。这些模式 SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 追加曲目到歌单

- **WHEN** 曲库含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --playlist-add Road --track /m/a.mp3 --track /m/b.mp3`
- **THEN** Road 末尾按顺序包含 a、b，标准输出打印 `Added 2 tracks to Road` 并退出 0
- **AND** 再次运行同一命令打印 `Added 0 tracks to Road` 且不重复

#### Scenario: 移除歌单曲目

- **WHEN** 歌单 Road 含 a、b，曲库另有 c 但 c 不在 Road，用户运行 `music-tui --playlist-remove Road --track /m/a.mp3 --track /m/c.mp3`
- **THEN** 只移除 a（c 被跳过），标准输出打印 `Removed 1 tracks from Road` 并退出 0

#### Scenario: 路径无效时不修改歌单

- **WHEN** 用户运行 `--playlist-add Road --track /m/a.mp3 --track /m/unknown.mp3`
- **THEN** 标准错误输出可读错误并退出非 0，Road 保持不变

#### Scenario: 参数错误与冲突

- **WHEN** 用户只提供 `--playlist-add Road` 而无 `--track`，或提供 `--track /m/a.mp3` 而无 `--playlist-add`/`--playlist-remove`，或同时提供 `--playlist-tracks Road` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 播放历史列出命令行

命令行 SHALL 支持 `-history` / `--history`：打开本地数据库后按最新在前的顺序输出最近播放曲目，每行 `艺术家<TAB>标题<TAB>路径<TAB>播放时间`（RFC3339，未知时间输出 `-`，艺术家为空回退专辑艺术家），最后打印 `<N> history entries`；空历史只打印 `0 history entries`，退出 0。命令行 SHALL 支持 `-top-played` / `--top-played`：按播放次数从高到低输出 `艺术家<TAB>标题<TAB>路径<TAB>播放次数`，最后打印 `<N> tracks`；无统计只打印 `0 tracks`，退出 0。两者互斥或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；不得启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。帮助输出 SHALL 列出这两个选项。

#### Scenario: 列出最近播放

- **WHEN** 播放历史含两条记录（最新为艺术家 X 的曲目 A），用户运行 `music-tui --history`
- **THEN** 标准输出先打印曲目 A 的 `X<TAB>标题A<TAB>路径A<TAB>播放时间` 行，再打印较早的曲目 B 行，最后打印 `2 history entries`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空历史与空统计

- **WHEN** 没有任何播放历史或播放统计时分别运行 `--history` 或 `--top-played`
- **THEN** 分别只打印 `0 history entries` 或 `0 tracks` 并退出 0

#### Scenario: 列出最常播放

- **WHEN** 播放统计含曲目 A（5 次）与曲目 B（2 次），用户运行 `music-tui --top-played`
- **THEN** 标准输出按次数从高到低打印两行（末列为播放次数），最后打印 `2 tracks`
- **AND** 退出码为 0

#### Scenario: 互斥与参数错误

- **WHEN** 用户同时提供 `--history` 与 `--top-played`，或提供 `--history` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 播放历史导出命令行

`--export-out <路径>` 与 `--history` 或 `--top-played` 同时提供时 SHALL 不打印列表，而把对应曲目按相同顺序写出为扩展 M3U 文件（格式与歌单导出一致），向标准输出打印 `Exported N tracks to <路径>` 并退出 0；无条目时写出仅含 `#EXTM3U` 头的文件并同样退出 0。写出失败时 SHALL 向标准错误输出可读错误并退出非 0。`--export-out` 只能配合 `--export-playlist`、`--search`、`--history` 或 `--top-played`，否则 SHALL 作为参数错误退出非 0。导出模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 导出历史

- **WHEN** 播放历史含曲目 A、B（A 最新），用户运行 `music-tui --history --export-out /tmp/h.m3u`
- **THEN** `/tmp/h.m3u` 按 A、B 顺序写出 M3U 内容，标准输出打印 `Exported 2 tracks to /tmp/h.m3u` 并退出 0

#### Scenario: 导出最常播放排行

- **WHEN** 播放统计含曲目 A（5 次）与曲目 B（2 次），用户运行 `music-tui --top-played --export-out /tmp/t.m3u`
- **THEN** `/tmp/t.m3u` 按 A、B 顺序写出 M3U 内容并打印 `Exported 2 tracks to /tmp/t.m3u`

#### Scenario: 缺少配合模式

- **WHEN** 用户只提供 `--export-out /tmp/x.m3u` 而未配合允许的列表或导出模式
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 歌单排序命令行

命令行 SHALL 支持 `-sort-playlist <名称>` / `--sort-playlist <名称>` 配合 `-sort-by <字段>` / `--sort-by <字段>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），用与 TUI 曲目列表相同的排序语义（字段 `artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`，Tie 回退默认艺术家/专辑顺序）重排该歌单曲目并持久化，向标准输出打印 `Sorted N tracks in <名称> by <字段>` 后退出 0；空歌单只打印 `Sorted 0 tracks in <名称> by <字段>` 且不修改数据。两个选项必须成对出现，字段不属于允许集合、名称为空白、缺少配对选项或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不修改歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 按标题排序歌单

- **WHEN** 歌单 Road 含曲目 B、A、C，用户运行 `music-tui --sort-playlist Road --sort-by title`
- **THEN** Road 按标题升序持久化，标准输出打印 `Sorted 3 tracks in Road by title` 并退出 0

#### Scenario: 空歌单排序

- **WHEN** 歌单 Road 为空，用户运行 `--sort-playlist Road --sort-by year`
- **THEN** 打印 `Sorted 0 tracks in Road by year` 并退出 0，不改动数据库

#### Scenario: 非法字段或缺少配对

- **WHEN** 用户提供未知 `--sort-by genre`，或只提供 `--sort-playlist Road` 而无 `--sort-by`，或只提供 `--sort-by title`
- **THEN** 标准错误输出参数错误并退出非 0

#### Scenario: 歌单不存在

- **WHEN** 用户对不存在的歌单运行排序
- **THEN** 标准错误输出可读错误并退出非 0

### Requirement: 歌单复制命令行

命令行 SHALL 支持 `-copy-playlist <名称>` / `--copy-playlist <名称>` 与可选的 `-copy-to <新名称>` / `--copy-to <新名称>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），按 TUI 复制歌单语义创建包含相同仍存在曲目与顺序的新歌单——未提供 `--copy-to` 时名称取 `<原名> (copy)` 并按需追加递增数字后缀，提供时以该名称为基础并对重名追加数字后缀；向标准输出打印 `Copied <原名> to <新名>` 后退出 0。名称为空白、`--copy-to` 未配合 `--copy-playlist`、与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不创建新歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 默认名称复制歌单

- **WHEN** 歌单 Road 含 2 首曲目且无同名副本，用户运行 `music-tui --copy-playlist Road`
- **THEN** 创建歌单 `Road (copy)` 含相同曲目与顺序，标准输出打印 `Copied Road to Road (copy)` 并退出 0

#### Scenario: 自定义名称复制

- **WHEN** 用户运行 `music-tui --copy-playlist Road --copy-to Backup`
- **THEN** 创建歌单 `Backup` 并打印 `Copied Road to Backup`

#### Scenario: 新名称重名递增

- **WHEN** 已存在名为 `Road (copy)` 的歌单且用户再次运行 `--copy-playlist Road`
- **THEN** 新歌单名为 `Road (copy 2)`（或既有递增规则的后缀）

#### Scenario: 参数错误与歌单不存在

- **WHEN** 用户只提供 `--copy-to X`，或复制不存在的歌单
- **THEN** 输出可读错误并退出非 0

### Requirement: 歌单合并命令行

命令行 SHALL 支持 `-merge-playlist <源名称>` / `--merge-playlist <源名称>` 配合 `-into-playlist <目标名称>` / `--into-playlist <目标名称>`：打开本地数据库后按名称查找歌单（`favorites` 对应内置收藏歌单），把源歌单中仍存在于曲库的曲目按源歌单顺序追加到目标歌单末尾，已在目标歌单中的曲目跳过，向标准输出打印 `Merged N tracks into <目标名称>` 后退出 0（空源歌单打印 `Merged 0 tracks into <目标名称>`）；目标歌单不存在时 SHALL 以目标名称为基础创建新歌单（重名追加数字后缀）并写入全部源曲目。两个选项必须成对出现，任一为空白、源与目标名称相同（不区分大小写）、或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0；源歌单不存在或读写数据库失败时 SHALL 输出可读错误并退出非 0 且不修改任何歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 合并到已有歌单

- **WHEN** 源歌单 A 含曲目 x、y、z，目标歌单 B 含 y，用户运行 `music-tui --merge-playlist A --into-playlist B`
- **THEN** B 末尾追加 x、z（保留原有顺序，y 去重跳过），标准输出打印 `Merged 2 tracks into B` 并退出 0

#### Scenario: 目标歌单不存在时创建

- **WHEN** 目标歌单 C 不存在且源歌单 A 含 3 首曲目，用户运行 `--merge-playlist A --into-playlist C`
- **THEN** 创建歌单 C 并写入 3 首曲目，打印 `Merged 3 tracks into C` 并退出 0

#### Scenario: 合并到收藏歌单

- **WHEN** 用户运行 `--merge-playlist A --into-playlist favorites`
- **THEN** 源歌单曲目追加到内置收藏歌单并打印合并数量

#### Scenario: 参数错误与源不存在

- **WHEN** 用户只提供 `--merge-playlist A` 而无 `--into-playlist`，或源与目标相同，或源歌单不存在
- **THEN** 输出可读错误并退出非 0，且不修改任何歌单

### Requirement: 歌单批量导出命令行

命令行 SHALL 支持 `-export-all-playlists` / `--export-all-playlists` 与可选的 `-export-dir <目录>` / `--export-dir <目录>`：把每个歌单分别写出为扩展 M3U 文件到指定目录（未指定时为数据目录 `exports`），文件名由安全化歌单名加 `.m3u` 构成（收藏歌单为 `Favorites.m3u`），已存在同名文件时 SHALL NOT 覆盖而追加 `-2`、`-3`… 后缀。完成后向标准输出打印 `Exported N playlists to <目录>` 并退出 0；无歌单时打印 `Exported 0 playlists to <目录>`。`--export-dir` 只允许配合 `--export-all-playlists` 且值非空，`--export-all-playlists` 与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据；读写失败时输出可读错误并退出非 0。

#### Scenario: 导出全部歌单

- **WHEN** 数据库包含收藏、Road（2 首）与 Late Night（1 首）三个歌单，用户运行 `music-tui --export-all-playlists --export-dir /tmp/out`
- **THEN** `/tmp/out` 生成 `Favorites.m3u`、`Road.m3u`、`Late Night.m3u`，标准输出打印 `Exported 3 playlists to /tmp/out` 并退出 0

#### Scenario: 已存在文件不覆盖

- **WHEN** 目标目录已存在 `Road.m3u`，用户再次导出全部歌单
- **THEN** 新文件写为 `Road-2.m3u`，原有 `Road.m3u` 保持不变

#### Scenario: 空数据库导出

- **WHEN** 数据库中没有任何歌单，用户运行 `--export-all-playlists --export-dir /tmp/out`
- **THEN** 标准输出打印 `Exported 0 playlists to /tmp/out` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户只提供 `--export-dir /tmp/out` 而无 `--export-all-playlists`，或同时提供 `--export-all-playlists` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 歌单批量导入命令行

命令行 SHALL 支持 `-import-all-playlists <目录>` / `--import-all-playlists <目录>`：打开本地数据库后按文件名字典序扫描该目录下所有 `.m3u` 文件（不递归子目录），逐个解析并以 M3U 文件基名作为歌单名导入新歌单（重名自动追加数字后缀，未匹配曲库路径静默跳过），完成后向标准输出打印 `Imported N playlists (M tracks)` 并退出 0；目录中没有 `.m3u` 文件时打印 `Imported 0 playlists (0 tracks)` 并退出 0。目录缺失、不是目录、任一 M3U 文件解析失败或读写出错时 SHALL 向标准错误输出可读错误并退出非 0。目录参数为空白或与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改播放队列与播放状态。帮助输出 SHALL 列出该选项。

#### Scenario: 批量导入目录中的歌单

- **WHEN** 目录中有 `Road.m3u`（匹配 2 首曲目）与 `Late Night.m3u`（匹配 1 首曲目），用户运行 `music-tui --import-all-playlists /tmp/backup`
- **THEN** 创建歌单 Road 与 Late Night，标准输出打印 `Imported 2 playlists (3 tracks)` 并退出 0

#### Scenario: 重名自动后缀

- **WHEN** 数据库中已存在歌单 Road 且再次运行 `--import-all-playlists /tmp/backup`
- **THEN** 新导入的歌单命名为 `Road (2)`，原有 Road 保持不变

#### Scenario: 空目录

- **WHEN** 目录中没有 `.m3u` 文件时运行 `--import-all-playlists <目录>`
- **THEN** 标准输出打印 `Imported 0 playlists (0 tracks)` 并退出 0

#### Scenario: 参数错误

- **WHEN** 参数为空白或同时提供 `--import-all-playlists <目录>` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0

#### Scenario: 目录不存在或解析失败

- **WHEN** 用户提供不存在的目录或目录中含损坏的 M3U 文件
- **THEN** 标准错误输出可读错误并退出非 0

### Requirement: 清空状态命令行

命令行 SHALL 提供 `--clear-queue`、`--clear-history`、`--clear-stats` 三个一次性模式，分别清空持久化播放队列、最近播放历史与播放统计，并分别打印 `Cleared N queued tracks`、`Cleared N history entries`、`Cleared N play stats`（N 为清空前的条目数，空状态为 0）。三者与自身及其他一次性模式互斥，冲突时退出码为 2 且不改动数据；清空任一状态 SHALL NOT 影响其余状态、曲库或歌单。

#### Scenario: 清空播放队列

- **WHEN** 持久化队列含 2 首曲目且用户运行 `--clear-queue`
- **THEN** 持久化队列清空并输出 `Cleared 2 queued tracks`
- **AND** 播放历史、播放统计与歌单保持不变

#### Scenario: 清空最近播放历史

- **WHEN** 播放历史有 1 条记录且用户运行 `--clear-history`
- **THEN** 历史清空并输出 `Cleared 1 history entries`
- **AND** 累计播放统计保持不变

#### Scenario: 清空播放统计

- **WHEN** 存在 1 条播放统计且用户运行 `--clear-stats`
- **THEN** 统计清空并输出 `Cleared 1 play stats`
- **AND** 播放历史保持不变

#### Scenario: 空状态

- **WHEN** 状态为空时运行对应清空模式
- **THEN** 输出以 0 结尾的汇总行并以 0 退出

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--clear-queue` 与 `--clear-history`，或同时传入 `--clear-stats` 与 `--stats`
- **THEN** 命令以 2 退出并输出可读错误
- **AND** 不改动任何状态

### Requirement: 歌词偏移命令行

命令行 SHALL 支持 `--lyrics-offset <曲目路径>` 配合 `--offset-ms <毫秒>`：按路径查找曲库曲目并写入（覆盖）其歌词偏移，范围夹紧到 ±30000 毫秒，打印 `Set lyrics offset for <标题> to <带符号秒数>s`；找不到曲目时输出错误并以 1 退出。命令行 SHALL 支持 `--clear-lyrics-offsets` 删除全部以 `lyrics_offset.` 开头的设置并打印 `Cleared N lyrics offsets`。两模式互斥并与其他一次性模式互斥（退出 2）；缺少配对的 `--offset-ms` 或毫秒值非整数时退出 2。

#### Scenario: 设置曲目偏移

- **WHEN** 曲库中存在路径 `/m/a.mp3` 且用户运行 `--lyrics-offset /m/a.mp3 --offset-ms 1500`
- **THEN** 该曲目的 `lyrics_offset.<id>` 设置为 `1500` 并输出 `Set lyrics offset for Alpha to +1.5s`

#### Scenario: 负偏移与夹紧

- **WHEN** 用户运行 `--lyrics-offset /m/a.mp3 --offset-ms -90000`
- **THEN** 保存的偏移为 `-30000`

#### Scenario: 找不到曲目

- **WHEN** 给定路径不在曲库中
- **THEN** 命令输出可读错误并以 1 退出且不写入任何设置

#### Scenario: 清除全部偏移

- **WHEN** 数据库中存在 2 条歌词偏移设置且用户运行 `--clear-lyrics-offsets`
- **THEN** 两条设置被删除并输出 `Cleared 2 lyrics offsets`
- **AND** 其他设置保持不变

#### Scenario: 参数错误

- **WHEN** 用户只传 `--lyrics-offset` 未配对 `--offset-ms`，或 `--offset-ms` 不是整数
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 数据库备份恢复命令行

命令行 SHALL 支持 `--export-backup <路径>`：把当前数据库一致地导出到目标路径，目标已存在时不覆盖并退出 1，成功后打印 `Backed up database to <路径>`。命令行 SHALL 支持 `--import-backup <路径>`：校验来源为包含 tracks、playlists、settings 表的 SQLite 数据库后整体替换主数据库并打印 `Restored database from <路径> (<N> tracks)`；来源缺失、损坏或结构不符时退出 1 且不改动现有数据库。两模式互斥并与其他一次性模式互斥（退出 2）。

#### Scenario: 导出备份

- **WHEN** 曲库含 3 首曲目且用户运行 `--export-backup /tmp/backup.db`（目标不存在）
- **THEN** 生成可打开的 SQLite 文件并输出 `Backed up database to /tmp/backup.db`
- **AND** 备份文件包含全部曲目与歌单

#### Scenario: 目标已存在不覆盖

- **WHEN** 目标路径已有文件时运行 `--export-backup`
- **THEN** 命令退出 1 并输出可读错误
- **AND** 目标文件内容不变

#### Scenario: 恢复备份

- **WHEN** 备份文件含 3 首曲目且主库为空时运行 `--import-backup <路径>`
- **THEN** 主库恢复为 3 首曲目并输出 `Restored database from <路径> (3 tracks)`

#### Scenario: 无效备份

- **WHEN** 来源文件不存在或不是 SQLite 数据库
- **THEN** 命令退出 1 并输出可读错误
- **AND** 主库内容保持不变

### Requirement: 歌单去重命令行

命令行 SHALL 支持 `--dedupe-playlist <名称>`：按名称查找歌单（`favorites` 不区分大小写），以规范化的小写 艺术家/专辑/标题 作为歌曲身份，每个身份只保留音质最高的一条（同音质保留先出现者），其余移除并写回歌单，打印 `Deduplicated <名称>: removed N tracks`；没有重复时打印 removed 0 且不改动歌单。空白名称或与其他一次性模式同时提供 SHALL 以退出码 2 退出；歌单不存在 SHALL 以 1 退出并输出可读错误。

#### Scenario: 同一歌曲的 MP3 与 FLAC 版本去重

- **WHEN** 歌单依次包含同一歌曲的 MP3 版本、FLAC 版本与另一首歌曲，且用户运行 `--dedupe-playlist Road`
- **THEN** FLAC 版本与另一首歌曲被保留并按原顺序写回
- **AND** 输出 `Deduplicated Road: removed 1 tracks`

#### Scenario: 同音质保留先出现者

- **WHEN** 歌单包含同一歌曲的两条 FLAC 版本
- **THEN** 保留先出现的那一条

#### Scenario: 无重复歌单

- **WHEN** 歌单中每首歌曲身份都不同且用户运行该模式
- **THEN** 输出 `removed 0 tracks` 且歌单顺序不变

#### Scenario: favorites 名称

- **WHEN** 收藏歌单含同一歌曲的多个版本且用户运行 `--dedupe-playlist favorites`
- **THEN** 收藏歌单去重并输出 `Deduplicated Favorites: removed N tracks`

#### Scenario: 参数错误与歌单缺失

- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误
- **WHEN** 名称不存在
- **THEN** 以 1 退出并输出可读错误

### Requirement: 设置项命令行读写

命令行 SHALL 支持 `--get-setting <键>` 读取单个设置并以单独一行打印其值（不存在时打印空行并以 0 退出）；SHALL 支持可重复的 `--set-setting <键>=<值>`，在首个等号处切分键与值（值可为空或包含等号），按出现顺序把全部键值写入设置（同键后者覆盖前者）并打印 `Set <N> settings`（N 为去重后的键数）。空键、缺少等号的参数、两模式同时使用或与其他一次性模式同时使用 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 写入并读取设置

- **WHEN** 用户运行 `--set-setting volume=0.8` 后再运行 `--get-setting volume`
- **THEN** 第二条命令输出 `0.8` 并以 0 退出

#### Scenario: 读取不存在的键

- **WHEN** 用户读取数据库中不存在的键
- **THEN** 命令输出空行并以 0 退出

#### Scenario: 重复键后者覆盖且值包含等号

- **WHEN** 用户运行 `--set-setting a=1 --set-setting a=2 --set-setting b=x=y`
- **THEN** 设置 a 的值为 `2`、b 的值为 `x=y` 并输出 `Set 2 settings`

#### Scenario: 参数错误

- **WHEN** 用户传入 `--set-setting noequals`、`--set-setting =v`、`--get-setting ""` 或与其他一次性模式组合
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 队列保存为歌单命令行

命令行 SHALL 支持 `--save-queue-playlist <名称>`：打开本地数据库后读取持久化播放队列，按队列顺序把仍存在于曲库的曲目保存为名为 `<名称>` 的新歌单（缺失曲目跳过，重名自动追加 ` (2)`、` (3)` 等后缀），并打印 `Saved N tracks to <实际歌单名>`；队列为空时仍创建空歌单并打印 `Saved 0 tracks to …`，且不改动队列本身。名称为空或与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 保存队列为新歌单

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库）且用户运行 `--save-queue-playlist Road`（Road 不存在）
- **THEN** 创建名为 Road 的歌单依次包含 a、b 并输出 `Saved 2 tracks to Road`
- **AND** 持久化队列保持 a、ghost、b 不变

#### Scenario: 重名追加后缀

- **WHEN** 已存在名为 Road 的歌单且用户再次运行 `--save-queue-playlist Road`
- **THEN** 新歌单命名为 `Road (2)` 并输出 `Saved N tracks to Road (2)`

#### Scenario: 空队列

- **WHEN** 持久化队列为空且用户运行 `--save-queue-playlist Empty`
- **THEN** 创建空歌单并输出 `Saved 0 tracks to Empty`

#### Scenario: 参数错误

- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 新建歌单命令行

命令行 SHALL 支持 `--create-playlist <名称>`：打开本地数据库后创建名为 `<名称>` 的空歌单（若已存在同名歌单则依次追加 ` (2)`、` (3)` 等后缀），打印 `Created playlist <实际歌单名>`。空白名称或与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误；名称 `favorites`（不区分大小写）SHALL 被拒绝并以 1 退出。

#### Scenario: 创建空歌单

- **WHEN** 用户运行 `--create-playlist Road` 且不存在同名歌单
- **THEN** 创建一个名为 Road 的空歌单并输出 `Created playlist Road`
- **AND** 歌单列表查询包含该歌单且曲目数为 0

#### Scenario: 重名追加后缀

- **WHEN** 已存在名为 Road 的歌单且用户再次运行 `--create-playlist Road`
- **THEN** 新歌单命名为 `Road (2)` 并输出 `Created playlist Road (2)`

#### Scenario: 保留名与空名

- **WHEN** 用户运行 `--create-playlist favorites`
- **THEN** 以 1 退出并输出可读错误且不创建歌单
- **WHEN** 名称为空或同时传入其他一次性模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 曲库统计 JSON 输出

命令行 SHALL 支持 `--stats-json`：打开本地数据库后向标准输出打印一个 JSON 对象，包含 `tracks`（曲目总数）、`total_duration_ms`（总时长毫秒）、`total_size_bytes`（文件大小合计字节）、`formats`（格式名到数量的对象，未知格式记为 Unknown）、`playlists`（不含内置收藏的歌单数）与 `history_entries`（播放历史条目数）。`--stats-json` 与其他一次性模式（包括 `--stats`）互斥，冲突时以退出码 2 退出。

#### Scenario: 输出 JSON 统计

- **WHEN** 曲库含 2 首 MP3、1 首 FLAC、1 个普通歌单与 1 条历史记录且用户运行 `--stats-json`
- **THEN** 输出可解析的 JSON 且 `tracks` 为 3、`formats` 为 `{"FLAC":1,"MP3":2}`、`playlists` 为 1、`history_entries` 为 1
- **AND** `total_duration_ms` 与 `total_size_bytes` 等于各曲目时长与大小之和

#### Scenario: 空库输出

- **WHEN** 曲库为空且用户运行 `--stats-json`
- **THEN** 输出 JSON 且 `tracks` 为 0、`formats` 为空对象、其余计数为 0

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--stats-json` 与 `--stats` 或任意其他一次性模式
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 歌单列表 JSON 输出

命令行 SHALL 支持 `--list-playlists-json`：按 `--list-playlists` 相同的显示顺序输出 JSON 数组（空库为空数组 `[]`），每项含 `id`、`name`、`tracks`（仍在曲库中的曲目数）、`duration_ms`（曲目总时长毫秒）与 `favorites`（是否为内置收藏歌单，布尔值）。该模式与其他一次性模式（包括 `--list-playlists`）互斥，冲突时以退出码 2 退出。

#### Scenario: 输出歌单数组

- **WHEN** 数据库含内置收藏与歌单 Road（2 首曲目，总时长 600000 毫秒）且用户运行 `--list-playlists-json`
- **THEN** 输出可解析的 JSON 数组，首项为 `favorites` 且 `favorites` 为 true
- **AND** Road 项的 `tracks` 为 2 且 `duration_ms` 为 600000

#### Scenario: 空库输出空数组

- **WHEN** 数据库没有歌单且用户运行 `--list-playlists-json`
- **THEN** 输出 `[]`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--list-playlists-json` 与 `--list-playlists` 或其他一次性模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 最近播放 JSON 输出

命令行 SHALL 支持 `--history-json`：打开本地数据库后按 `--history` 相同顺序（最新在前）输出 JSON 数组（空历史为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）与 `played_at`（UTC RFC3339，未知为 `null`）。艺术家取清空控制字符后的艺术家，为空回退专辑艺术家。该模式与其他一次性模式（含 `--history`、`--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。

#### Scenario: 输出最近播放 JSON

- **WHEN** 播放历史含艺术家 X 的曲目 Alpha（路径 `/m/a.mp3`，时长 60 秒，MP3，播放时间 2026-01-02T03:04:05Z），用户运行 `music-tui --history-json`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`artist` 为 `X`、`title` 为 `Alpha`、`path` 为 `/m/a.mp3`、`duration_ms` 为 60000、`format` 为 `MP3`、`played_at` 为 `2026-01-02T03:04:05Z`

#### Scenario: 空历史与未知时间

- **WHEN** 没有播放历史时运行 `--history-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 历史条目播放时间未知
- **THEN** 该项 `played_at` 为 `null`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--history-json` 与 `--history` 或 `--stats`，或 `--history-json --export-out /tmp/x.m3u`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 最常播放 JSON 输出

命令行 SHALL 支持 `--top-played-json`：打开本地数据库后按 `--top-played` 相同顺序（播放次数降序）输出 JSON 数组（无统计为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）、`play_count` 与 `last_played_at`（UTC RFC3339 或 `null`）。艺术家取清空控制字符后的艺术家，为空回退专辑艺术家。该模式与其他一次性模式（含 `--top-played`、`--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据；读取失败输出可读错误并退出非 0。

#### Scenario: 输出最常播放 JSON

- **WHEN** 曲目 a（艺术家 X）播放 5 次、曲目 c（无艺术家、专辑艺术家 Comp Artist）播放 2 次且用户运行 `music-tui --top-played-json`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`play_count` 为 5，次项 `id` 为 `c`、`play_count` 为 2
- **AND** 次项 `artist` 为 `Comp Artist`

#### Scenario: 无统计与未知时间

- **WHEN** 没有播放统计时运行 `--top-played-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 统计条目最近播放时间未知
- **THEN** 该项 `last_played_at` 为 `null`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--top-played-json` 与 `--top-played`、`--history-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单曲目 JSON 输出

命令行 SHALL 支持 `--playlist-tracks-json <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），按歌单顺序输出 JSON 数组（空歌单为 `[]`），每项含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`path`、`duration_ms`（毫秒）与 `format`（未知为 `Unknown`）。名称为空白时以退出码 2 退出；歌单不存在时向标准错误输出可读错误并以 1 退出。该模式与其他一次性模式（含 `--playlist-tracks` 与 `--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据。

#### Scenario: 列出歌单曲目 JSON

- **WHEN** 歌单 Road 含曲目 a（艺术家 X，标题 Alpha，路径 `/m/a.mp3`，MP3）与曲目 c（无艺术家，专辑艺术家 Comp Artist），用户运行 `music-tui --playlist-tracks-json Road`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`artist` 为 `X`、`title` 为 `Alpha`、`path` 为 `/m/a.mp3`、`format` 为 `MP3`
- **AND** 次项 `id` 为 `c` 且 `artist` 为 `Comp Artist`

#### Scenario: 空歌单与收藏歌单

- **WHEN** 歌单为空时运行 `--playlist-tracks-json Road`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 用户运行 `--playlist-tracks-json FAVORITES`
- **THEN** 输出内置收藏歌单的曲目数组并退出 0

#### Scenario: 无效名称与互斥报错

- **WHEN** 歌单不存在时运行 `--playlist-tracks-json Missing`
- **THEN** 标准错误输出可读错误并以 1 退出
- **WHEN** 名称为空白或同时传入 `--playlist-tracks`、`--list-playlists`、`--export-out /tmp/x.m3u` 等其他模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列查看文本命令行

命令行 SHALL 支持 `--queue-tracks`：打开本地数据库后按持久化队列顺序为每首仍在曲库中的曲目打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家，清除控制字符），缺失曲目跳过，最后打印 `<N> tracks`（N 为实际打印的曲目数）；空队列只打印 `0 tracks`。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与数据；与本文件中的其他一次性模式互斥，冲突时以退出码 2 退出并输出可读错误；读取失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 列出队列曲目

- **WHEN** 持久化队列为 a、b 且曲库含曲目 a（艺术家 X，标题 Alpha，路径 `/m/a.mp3`）与 b（艺术家 Y），用户运行 `music-tui --queue-tracks`
- **THEN** 标准输出依次打印 `X<TAB>Alpha<TAB>/m/a.mp3`、`Y<TAB>…<TAB>/m/b.mp3` 与 `2 tracks`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 缺失曲目跳过与空队列

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库）
- **THEN** 只打印 a 与 b 两行且末行为 `2 tracks`
- **WHEN** 队列为空
- **THEN** 只打印 `0 tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-tracks` 与 `--export-queue /tmp/q.m3u` 或 `--queue /m/a.mp3`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列查看 JSON 命令行

命令行 SHALL 支持 `--queue-json`：打开本地数据库后按持久化队列顺序输出 JSON 数组（空队列为 `[]`）。曲库中存在的条目含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）与 `missing` 为 `false`；已不在曲库的队列 ID SHALL 保留为只含 `id` 与 `missing` 为 `true` 的对象（其余字段省略）。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与数据；与本文件中的其他一次性模式互斥，冲突时以退出码 2 退出并输出可读错误；读取失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 输出队列 JSON

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库），a 为艺术家 X 的 Alpha 曲目，用户运行 `music-tui --queue-json`
- **THEN** 输出可解析的 JSON 数组，共 3 项
- **AND** 首项 `id` 为 `a`、`artist` 为 `X`、`missing` 为 `false`
- **AND** 次项只有 `id` 为 `ghost` 与 `missing` 为 `true`（`title`、`artist`、`path` 等字段省略）
- **AND** 末项 `id` 为 `b`

#### Scenario: 空队列 JSON

- **WHEN** 持久化队列为空
- **THEN** 输出 `[]` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-json` 与 `--queue-tracks` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单随机重排命令行

命令行 SHALL 支持 `--shuffle-playlist <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），用与 TUI 随机重排相同的语义（Fisher-Yates，仅曲库仍存在的曲目，位置连续持久化）重排并持久化，向标准输出打印 `Shuffled N tracks in <名称>` 后退出 0；空歌单或仅一首曲目的歌单为无操作但仍打印摘要。名称为空白、与其他一次性模式同时提供 SHALL 以退出码 2 退出并输出可读错误；歌单不存在或读写失败时 SHALL 向标准错误输出可读错误并以 1 退出且不修改歌单。该模式 SHALL NOT 启动 TUI、初始化音频或修改队列与播放状态。

#### Scenario: 随机重排歌单

- **WHEN** 歌单 Road 含 4 首曲目，用户运行 `music-tui --shuffle-playlist Road`
- **THEN** 标准输出打印 `Shuffled 4 tracks in Road` 并退出 0
- **AND** 歌单曲目集合不变且位置为连续的 0..3

#### Scenario: 空歌单与单曲歌单

- **WHEN** 歌单为空或仅有 1 首曲目时运行 `--shuffle-playlist Road`
- **THEN** 歌单顺序不变
- **AND** 分别打印 `Shuffled 0 tracks in Road` / `Shuffled 1 tracks in Road` 并退出 0

#### Scenario: 不存在歌单与参数错误

- **WHEN** 歌单不存在时运行 `--shuffle-playlist Missing`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 名称为空或同时传入 `--list-playlists`、`--sort-playlist Road --sort-by title` 等其他模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列移除命令行

命令行 SHALL 支持可重复的 `--queue-remove <路径>`：打开本地数据库后把持久化队列中匹配这些路径（清理后路径与曲库一致比较）的条目移除并保存，向标准输出打印 `Removed N tracks from the queue` 后退出 0（N 为实际移除的队列条目数，含重复出现的同一 ID）。未匹配任何曲库或未在队列中的路径 SHALL 静默跳过；路径为空白或与任何其他一次性模式同时提供时 SHALL 作为参数错误以退出码 2 退出；读写数据库失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 移除队列曲目

- **WHEN** 持久化队列为 a、b、c 且曲库含 `/m/a.mp3`、`/m/b.mp3`、`/m/c.mp3`，用户运行 `music-tui --queue-remove /m/a.mp3 --queue-remove /m/c.mp3`
- **THEN** 队列只剩 b 并打印 `Removed 2 tracks from the queue` 并退出 0

#### Scenario: 跳过未知与不在队列的路径

- **WHEN** 队列为 a、b，用户运行 `--queue-remove /m/a.mp3 --queue-remove /m/unknown.mp3 --queue-remove /m/c.mp3`（c 在曲库但不在队列）
- **THEN** 队列只剩 b 并打印 `Removed 1 tracks from the queue` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户传入 `--queue-remove ""`，或同时传入 `--queue-remove /m/a.mp3` 与 `--clear-queue` 或 `--queue /m/b.mp3`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列悬空条目清理命令行

命令行 SHALL 支持 `--queue-prune`：打开本地数据库后移除持久化队列中已不在曲库的曲目 ID 并保存（剩余条目保持原顺序），向标准输出打印 `Removed N missing tracks from the queue` 后退出 0；没有悬空 ID 时 N 为 0 且队列不变（空队列保持为空）。该模式与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写数据库失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 清理悬空 ID

- **WHEN** 持久化队列为 a、ghost、b（ghost 不在曲库），用户运行 `music-tui --queue-prune`
- **THEN** 队列变为 a、b 并打印 `Removed 1 missing tracks from the queue` 并退出 0

#### Scenario: 无悬空 ID 与空队列

- **WHEN** 队列为 a、b 且都在曲库中
- **THEN** 队列不变并打印 `Removed 0 missing tracks from the queue` 并退出 0
- **WHEN** 队列为空
- **THEN** 队列保持为空并打印 `Removed 0 missing tracks from the queue` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-prune` 与 `--queue-tracks` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列移动命令行

命令行 SHALL 支持 `--queue-move <路径>` 配合 `--to-index <n>`：打开本地数据库后把持久化队列中匹配该路径（清理后路径与曲库一致比较）的第一个条目移动到 0 起始的目标下标 `n`（越界时夹紧到 `[0, 队列长度-1]`）并保存，向标准输出打印 `Moved <标题> to position <n+1>`（位置 1 起始）后退出 0。`--to-index` 负值、缺少配对选项、路径为空白或与其他一次性模式同时提供时 SHALL 作为参数错误以退出码 2 退出；路径无法匹配曲库曲目或该曲目不在队列中时 SHALL 向标准错误输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 移动队首到队尾

- **WHEN** 持久化队列为 a、b、c（曲库含对应路径），用户运行 `music-tui --queue-move /m/a.mp3 --to-index 2`
- **THEN** 队列变为 b、c、a 并打印 `Moved Alpha to position 3` 并退出 0

#### Scenario: 越界夹紧

- **WHEN** 队列为 a、b、c，用户运行 `--queue-move /m/a.mp3 --to-index 99`
- **THEN** 队列变为 b、c、a 并打印 `Moved Alpha to position 3` 并退出 0

#### Scenario: 路径未入队与参数错误

- **WHEN** 路径匹配曲库但不在队列中，或路径不匹配任何曲库曲目
- **THEN** 标准错误输出可读错误并退出 1 且队列不变
- **WHEN** 用户传入 `--queue-move /m/a.mp3`（缺 `--to-index`）、`--to-index -1`、`--to-index 1`（缺 `--queue-move`），或与 `--clear-queue` 等其他模式组合
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列反转命令行

命令行 SHALL 支持 `--queue-reverse`：打开本地数据库后反转持久化队列顺序并保存，向标准输出打印 `Reversed N queued tracks`（N 为队列条目数）后退出 0；队列为空或仅有 1 项时队列不变但仍打印摘要。与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写失败时输出可读错误并以 1 退出且不修改队列。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单与播放历史。

#### Scenario: 反转队列

- **WHEN** 持久化队列为 a、b、c，用户运行 `music-tui --queue-reverse`
- **THEN** 队列变为 c、b、a 并打印 `Reversed 3 queued tracks` 并退出 0

#### Scenario: 空队列与单条目队列

- **WHEN** 队列为空或仅有 1 项
- **THEN** 队列保持不变并分别打印 `Reversed 0 queued tracks` / `Reversed 1 queued tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-reverse` 与 `--queue-prune` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 全部歌单去重命令行

命令行 SHALL 支持 `--dedupe-all-playlists`：打开本地数据库后对每个歌单（按 `--list-playlists` 顺序，包含内置收藏歌单）使用与 `--dedupe-playlist` 相同的语义去重（小写艺术家、专辑与标题三元组相同视为重复，保留最高音质，音质相同保留首次出现），逐个歌单向标准输出打印 `Deduplicated <名称>: removed N tracks`，最后打印 `Deduplicated M playlists: removed K tracks`（M 为处理歌单数、K 为移除曲目总数）后退出 0；无重复时各歌单 N 为 0 且不改写歌单。与其他一次性模式（含 `--dedupe-playlist`）互斥，冲突以退出码 2 退出；读写数据库失败时向标准错误输出可读错误并以 1 退出。

#### Scenario: 批量去重多个歌单

- **WHEN** 歌单 Road 含同一歌曲的 MP3 与 FLAC 两个版本（标题、艺术家、专辑相同），歌单 Chill 无重复，且内置收藏歌单存在且为空
- **THEN** 标准输出依次打印收藏歌单、Road 与 Chill 各自的 `Deduplicated <名称>: removed N tracks` 行（Road 为 1，其余为 0）
- **AND** 最后一行打印 `Deduplicated 3 playlists: removed 1 tracks`
- **AND** Road 中保留 FLAC 版本且退出码为 0

#### Scenario: 无重复歌单不改写

- **WHEN** 所有歌单都没有重复歌曲
- **THEN** 每个歌单打印 `removed 0 tracks` 并打印汇总行，歌单顺序与内容不变

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--dedupe-all-playlists` 与 `--dedupe-playlist Road` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清除在线歌词缓存命令行

命令行 SHALL 支持 `--clear-lyrics-cache`：打开本地数据库后删除在线歌词缓存目录（`store.LyricsCacheDir()`，遵循 `XDG_CACHE_HOME`，默认 `~/.cache/music-tui/lyrics/`）中的全部缓存条目（`*.json` 文件与残留的 `.cache-*.tmp` 临时文件），向标准输出打印 `Cleared N lyrics cache entries`（N 为删除的 `*.json` 缓存条目数）后退出 0；目录为空或不存在时 N 为 0 并仍打印摘要。该模式 SHALL NOT 启动 TUI、初始化音频或修改歌单、队列、播放历史与歌词偏移设置；与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；删除失败时向标准错误输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 清理歌词缓存

- **WHEN** 缓存目录含 2 个 `*.json` 缓存条目与 1 个 `.cache-abc.tmp` 临时文件，用户运行 `music-tui --clear-lyrics-cache`
- **THEN** 这些文件全部被删除，标准输出打印 `Cleared 2 lyrics cache entries` 并退出 0

#### Scenario: 空缓存目录

- **WHEN** 缓存目录为空或不存在
- **THEN** 标准输出打印 `Cleared 0 lyrics cache entries` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--clear-lyrics-cache` 与 `--clear-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单比较命令行

命令行 SHALL 支持 `--playlist-diff <源歌单>` 配合 `--against-playlist <另一歌单>`，按两个歌单仍在曲库的曲目 ID 集合比较（`favorites` 不区分大小写）。默认按源歌单顺序输出仅源歌单独有的曲目行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家）并打印 `<N> tracks in <源歌单> only`；`--common` 输出共有曲目（源顺序）并打印 `<N> common tracks`；`--only-in-target` 按另一歌单顺序输出仅其独有的曲目并打印 `<N> tracks in <另一歌单> only`。均退出 0 且不修改歌单。参数错误或与其他一次性模式同时提供时以退出码 2 退出；歌单不存在时以 1 退出。

#### Scenario: 源歌单独有曲目

- **WHEN** 歌单 A 含曲目 a、b、c，歌单 B 含 b、c、d，用户运行 `music-tui --playlist-diff A --against-playlist B`
- **THEN** 标准输出只打印曲目 a 的 `艺术家<TAB>标题<TAB>路径` 一行
- **AND** 最后一行打印 `1 tracks in A only` 并退出 0

#### Scenario: 共有曲目

- **WHEN** 同样两个歌单且用户运行 `music-tui --playlist-diff A --against-playlist B --common`
- **THEN** 按 A 的顺序打印曲目 b、c 两行后打印 `2 common tracks` 并退出 0

#### Scenario: 另一歌单独有曲目

- **WHEN** 用户运行 `music-tui --playlist-diff A --against-playlist B --only-in-target`
- **THEN** 打印曲目 d 一行后打印 `1 tracks in B only` 并退出 0

#### Scenario: 歌单不存在与参数错误

- **WHEN** 任一歌单不存在
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 缺少 `--against-playlist`、任一为空白、`--common` 与 `--only-in-target` 同用、只给 `--common --against-playlist B` 或与 `--stats` 等其他模式组合
- **THEN** 以 2 退出并输出可读错误

### Requirement: 设置项列表命令行

命令行 SHALL 支持 `--list-settings` 与 `--list-settings-json`：打开本地数据库后 `--list-settings` 按设置键升序打印每行 `键<TAB>值`，`--list-settings-json` 输出键到值的 JSON 对象（无设置时 `{}`）；两者无设置时分别输出空与 `{}` 并退出 0，且 SHALL NOT 启动 TUI、初始化音频或修改数据。与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取失败时输出可读错误并以 1 退出。

#### Scenario: 列出现有设置

- **WHEN** 数据库设置含 `volume=0.8` 与 `language=zh`，用户运行 `music-tui --list-settings`
- **THEN** 标准输出依次打印 `language<TAB>zh` 与 `volume<TAB>0.8` 并退出 0
- **WHEN** 用户运行 `music-tui --list-settings-json`
- **THEN** 输出可解析的 JSON 对象且 `volume` 为 `0.8`、`language` 为 `zh`

#### Scenario: 无设置

- **WHEN** 数据库没有任何设置时分别运行 `--list-settings` 与 `--list-settings-json`
- **THEN** 前者无输出，后者输出 `{}`，均退出 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--list-settings` 与 `--list-settings-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 删除设置项命令行

命令行 SHALL 支持可重复的 `--unset-setting <键>`：打开本地数据库后在单个事务内删除列出的全部设置键，向标准输出打印 `Removed N settings`（N 为实际删除的键数，重复键与不存在的键不计）后退出 0。最终结果中未列出的设置项 SHALL 保持不变。键为空白、未提供键值或与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；删除失败时输出可读错误并以 1 退出。

#### Scenario: 删除设置项

- **WHEN** 数据库设置含 `a=1`、`b=2`、`c=3`，用户运行 `music-tui --unset-setting a --unset-setting c --unset-setting missing --unset-setting a`
- **THEN** 仅剩 `b=2` 并打印 `Removed 2 settings` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户传入 `--unset-setting ""`、`--unset-setting "  "`，或同时传入 `--unset-setting a` 与 `--set-setting b=1` 或 `--list-settings`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 曲库同步 JSON 输出

命令行 SHALL 支持 `--sync-json`：打开本地数据库后对已配置音乐目录（或可选位置参数 `music-dir` 指定的目录）执行与 `--sync` 相同的增量同步，并仅向标准输出打印一个 JSON 对象 `{"added": N, "updated": N, "deleted": N, "error": "<首个非致命扫描错误>"}`（无错误时 `error` 为 `null`），退出 0；目录不存在、不是目录或打开数据库失败时 SHALL 向标准错误输出可读错误并退出 1（不输出 JSON）。该模式 SHALL NOT 启动 TUI 或初始化音频；与其他一次性模式（含 `--sync`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；帮助输出 SHALL 列出该选项。

#### Scenario: 同步空目录输出 JSON

- **WHEN** 已配置音乐目录为空且用户运行 `music-tui --sync-json`
- **THEN** 标准输出为可解析的 JSON 对象且 `added`、`updated`、`deleted` 均为 0、`error` 为 `null`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 同步新增文件计数

- **WHEN** 音乐目录含 1 个可解析的音频文件且曲库为空，用户运行 `music-tui --sync-json` 后再次运行
- **THEN** 第一次的 `added` 为 1、`deleted` 为 0，第二次的 `added` 与 `deleted` 为 0

#### Scenario: 无效目录与模式冲突

- **WHEN** 目录不存在时运行 `--sync-json /no/such/dir`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 同时传入 `--sync-json` 与 `--sync` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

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

### Requirement: 歌词偏移列表命令行

命令行 SHALL 支持 `--list-lyrics-offsets`：打开本地数据库后读取所有 `lyrics_offset.` 前缀设置，按曲目路径升序为仍在曲库中的曲目打印 `曲目路径<TAB>偏移毫秒<TAB>带符号秒数`（秒数为一位小数，如 `+1.5s`、`-0.5s`），并最后打印 `<N> lyrics offsets`（N 为打印行数）；曲目已不在曲库的孤立偏移跳过，无偏移时只打印 `0 lyrics offsets` 并退出 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改数据；与其他一次性模式同用时以退出码 2 退出；读写失败时输出可读错误并以 1 退出。

#### Scenario: 列出歌词偏移

- **WHEN** 曲库含 `/m/a.mp3`（偏移 +1500 毫秒）与 `/m/b.mp3`（偏移 -500 毫秒），用户运行 `music-tui --list-lyrics-offsets`
- **THEN** 标准输出依次打印 `/m/a.mp3<TAB>1500<TAB>+1.5s` 与 `/m/b.mp3<TAB>-500<TAB>-0.5s`
- **AND** 最后一行打印 `2 lyrics offsets` 并退出 0

#### Scenario: 空列表与孤立偏移

- **WHEN** 没有歌词偏移设置时运行 `--list-lyrics-offsets`
- **THEN** 只打印 `0 lyrics offsets` 并退出 0
- **WHEN** 某偏移键指向不在曲库的曲目 ID
- **THEN** 该键不出现在输出与计数中

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--list-lyrics-offsets` 与 `--clear-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌词偏移 JSON 列表命令行

命令行 SHALL 支持 `--list-lyrics-offsets-json`：输出 JSON 数组（无偏移为 `[]`），每项含 `track_id`、`path`（曲目不在曲库时为 `null`）与 `offset_ms`（无法解析的值为 0）；按曲目路径升序排列，路径为 `null` 的项排在最后并按 `track_id` 升序；该模式 SHALL 保留孤立偏移键。与其他一次性模式同用时以退出码 2 退出；读取失败时输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出歌词偏移 JSON

- **WHEN** 曲库含 `/m/a.mp3` 且其偏移为 1500，另有偏移键指向不存在曲目 `ghost`（偏移 -500），用户运行 `music-tui --list-lyrics-offsets-json`
- **THEN** 输出 2 项：首项 `track_id` 为 `/m/a.mp3` 对应曲目 ID、`path` 为 `/m/a.mp3`、`offset_ms` 为 1500；次项 `track_id` 为 `ghost`、`path` 为 `null`、`offset_ms` 为 -500

#### Scenario: 无偏移与模式冲突

- **WHEN** 没有歌词偏移设置时运行 `--list-lyrics-offsets-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 同时传入 `--list-lyrics-offsets-json` 与 `--list-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 搜索 JSON 命令行

命令行 SHALL 支持 `--search-json <查询>`：打开本地数据库后按与 `--search` 相同的查询语义与曲库默认排序输出 JSON 数组（无匹配为 `[]`），每项含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`album`、`path`、`duration_ms`（毫秒）与 `format`（未知为 `Unknown`）。空查询或与其他一次性模式（含 `--search`、`--search-queue`、`--export-out`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取失败时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI、初始化音频或修改数据。

#### Scenario: 输出搜索 JSON

- **WHEN** 曲库含标题为 Night Train（艺术家 Oscar，专辑 Night）与 Night and Day（艺术家 Cole，专辑 Night）的两首曲目，用户运行 `music-tui --search-json "t:night"`
- **THEN** 输出可解析的 JSON 数组，顺序与 `--search "t:night"` 相同，每项含 id、artist、title、album、path、duration_ms、format 字段
- **AND** 退出码为 0

#### Scenario: 无匹配与空查询

- **WHEN** 查询不匹配任何曲目时运行 `--search-json "zzz"`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 查询为空白
- **THEN** 以 2 退出并输出可读错误

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--search-json` 与 `--search`、`--search-queue`、`--export-out /tmp/x.m3u` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 历史与统计命令行排序

命令行 SHALL 支持 `--sort-by-field <字段>`，仅配合 `--history`、`--history-json`、`--top-played` 或 `--top-played-json` 使用，字段取值为 `title`、`artist`、`album`、`format`、`year`、`duration`、`genre`、`rating`、`added`、`plays`、`last_played`。输出 SHALL 按对应字段与 TUI 浮层及曲库排序相同的规则稳定排序（同字段保持默认顺序；`added` 新在前且零时间排最后；`plays` / `last_played` 取本次调用的播放统计快照且未播放排最后），`--export-out` 与 JSON 使用相同顺序；未提供时输出不变。非法字段、未搭配上述模式或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；SHALL NOT 修改持久化数据。

#### Scenario: 按标题排序历史

- **WHEN** 最近播放历史含标题 "Beta"（较新）与 "Alpha"（较旧）的曲目，用户运行 `music-tui --history --sort-by-field title`
- **THEN** 输出中 "Alpha" 排在 "Beta" 之前，汇总行为 `<N> history entries` 并退出 0
- **WHEN** 用户运行 `--history-json --sort-by-field title`
- **THEN** JSON 数组同样以 "Alpha" 在首位

#### Scenario: 最常播放按艺术家排序且字段相同保持原顺序

- **WHEN** 最常播放统计中两首同艺术家曲目按播放次数 A 高于 B，用户运行 `--top-played --sort-by-field artist`
- **THEN** 同艺术家内 A 仍排在 B 前

#### Scenario: 按曲风排序历史与最常播放

- **WHEN** 最近播放历史含曲风为 Jazz、Rock 与缺失的曲目，用户运行 `music-tui --history --sort-by-field genre`
- **THEN** 输出按曲风名升序排列且缺失曲风的曲目排在最后，曲风相同保持默认顺序
- **WHEN** 用户运行 `--top-played-json --sort-by-field genre`
- **THEN** JSON 数组使用相同的曲风升序与缺失最后规则

#### Scenario: 按添加时间与播放统计排序

- **WHEN** 用户以 `--history --sort-by-field added` 或 `--top-played --sort-by-field added` 运行命令
- **THEN** 条目按添加时间新在前稳定排列，零添加时间条目排在最后
- **WHEN** 用户以 `--history --sort-by-field plays` 或 `--top-played --sort-by-field last_played` 运行命令
- **THEN** 条目分别按累计播放次数降序与最近播放时间降序稳定排列，未播放条目排在最后
- **WHEN** 附加 `--sort-desc`
- **THEN** 已播放或已有添加时间的条目方向反转，未播放与零添加时间条目仍排在最后

#### Scenario: 非法字段与模式约束

- **WHEN** 用户传入 `--sort-by-field nope`、或 `--sort-by-field title` 未搭配历史/统计模式、或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理类命令行试运行

命令行 SHALL 支持 `--dry-run` 修饰旗标，配合 `--clear-queue`、`--clear-history`、`--clear-stats`、`--clear-lyrics-offsets`、`--clear-lyrics-cache` 或 `--unset-setting` 使用。提供该旗标时 SHALL NOT 修改任何持久化数据或删除缓存文件，只向标准输出打印与真实清理相同计数口径的预览摘要：`Would clear N queued tracks`、`Would clear N history entries`、`Would clear N play stats`、`Would clear N lyrics offsets`、`Would clear N lyrics cache entries`、`Would remove N settings`，并退出 0。`--dry-run` 单独出现或与任何不受支持的一次性模式同用时 SHALL 作为参数错误以退出码 2 退出并输出可读错误。

#### Scenario: 试运行不修改数据

- **WHEN** 已保存队列含 2 个 ID，用户运行 `music-tui --clear-queue --dry-run`
- **THEN** 打印 `Would clear 2 queued tracks` 并退出 0
- **AND** 再次运行 `music-tui --queue-tracks` 仍显示原队列

#### Scenario: 设置项试运行只统计存在的键

- **WHEN** 设置含 `volume` 与 `language`，用户运行 `music-tui --unset-setting volume missing volume --dry-run`
- **THEN** 打印 `Would remove 1 settings` 并退出 0
- **AND** `volume` 设置仍存在

#### Scenario: 未搭配清理模式

- **WHEN** 用户单独运行 `music-tui --dry-run`，或运行 `music-tui --stats --dry-run`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单与队列写操作试运行

命令行 SHALL 支持 `--dry-run` 配合 `--delete-playlist <名称>`、`--queue-remove <路径>…`、`--queue-prune`、`--playlist-add <名称> --track <路径>…` 与 `--playlist-remove <名称> --track <路径>…` 使用。提供该旗标时 SHALL NOT 修改歌单、队列或任何持久化数据，只打印与真实执行同口径的预览摘要并退出 0。

#### Scenario: 删除歌单试运行

- **WHEN** 歌单 Road 含 2 首曲目，用户运行 `music-tui --delete-playlist Road --dry-run`
- **THEN** 打印 `Would delete playlist Road with 2 tracks` 并退出 0
- **AND** 歌单 Road 仍存在

#### Scenario: 歌单增删试运行

- **WHEN** 用户运行 `music-tui --playlist-add Road --track /m/a.mp3 --track /m/missing.mp3 --dry-run`
- **THEN** 打印 `Would add 1 tracks to Road` 并退出 0
- **AND** 歌单 Road 曲目数不变

#### Scenario: 队列清理试运行

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **AND** 队列内容不变

### Requirement: 写操作试运行摘要与校验

提供 `--dry-run` 时，标准输出 SHALL 打印与真实执行相同计数口径的预览摘要（支持的写模式与摘要文案由「试运行支持的模式」规定）。运行期校验（歌单不存在、队列项不在队列、目录或数据库错误、参数空白等）SHALL 与不带 `--dry-run` 时相同并以相同非 0 退出码退出；`--dry-run` 单独出现或与不受支持的模式同用时 SHALL 以退出码 2 退出并输出可读错误。复制预览中的副本名 SHALL 与真实执行时将使用的唯一名称一致（不实际创建）；合并到不存在的目标歌单时预览 SHALL 报告将新建的歌单名。

#### Scenario: 摘要文案与口径

- **WHEN** 队列含 2 个悬空 ID，用户运行 `music-tui --queue-prune --dry-run`
- **THEN** 打印 `Would remove 2 missing tracks from the queue` 并退出 0
- **WHEN** 歌单 Road 含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `--queue-remove /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 tracks from the queue` 并退出 0

#### Scenario: 校验与非法组合

- **WHEN** 歌单 Missing 不存在时运行 `music-tui --delete-playlist Missing --dry-run`
- **THEN** 向标准错误输出可读错误并以 1 退出
- **WHEN** 用户运行 `--dry-run` 单独出现或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列排序命令行

命令行 SHALL 支持 `--sort-queue` 配合 `--sort-by <字段>`（字段 `artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`，比较语义与本地曲库排序相同）：把持久化播放队列中仍在曲库的条目按所选字段稳定重排并写回，缺失曲目的条目保持在原索引位置不变，其余条目依次填入剩余位置；向标准输出打印 `Sorted N queued tracks`（N 为仍在曲库中的条目数）并退出 0。队列条目不超过 1 项时 SHALL NOT 修改队列且同样打印摘要。`--sort-queue` 与 `--sort-by` 必须成对出现；字段不属于允许集合、单独出现 `--sort-by` 或 `--sort-queue`、与其他一次性模式（含 `--sort-playlist`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；读写数据库失败时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 按标题排序队列

- **WHEN** 持久化队列含曲目 B 与曲目 A 且均在曲库中，用户运行 `music-tui --sort-queue --sort-by title`
- **THEN** 队列顺序变为 A、B 并打印 `Sorted 2 queued tracks`、退出 0

#### Scenario: 缺失条目保持位置

- **WHEN** 队列含 [B, ghost, A] 且 ghost 不在曲库、A 标题排在 B 之前，用户运行 `--sort-queue --sort-by title`
- **THEN** 队列变为 [A, ghost, B]，打印 `Sorted 2 queued tracks`

#### Scenario: 空队列与参数错误

- **WHEN** 队列为空时运行 `--sort-queue --sort-by title`
- **THEN** 打印 `Sorted 0 queued tracks` 并退出 0
- **WHEN** 用户只提供 `--sort-queue`、使用未知字段或同时提供 `--sort-playlist Road --sort-by title` 与 `--sort-queue`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单入队命令行

命令行 SHALL 支持 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写），把歌单曲目按歌单顺序加入持久化播放队列并跳过已在队列中的 ID；`--queue-playlist` 追加到队尾，`--queue-playlist-next` 把新入队曲目按歌单顺序插入队头（其余已有条目顺延）。两者向标准输出打印 `Queued N tracks from <名称>`（N 为新入队条数，收藏显示为 `Favorites`）并退出 0，不启动 TUI、不初始化音频、不修改歌单。名称为空白或与其他一次性模式同时提供时 SHALL 以退出码 2 退出；歌单不存在或数据库读写失败时 SHALL 输出可读错误并以 1 退出。

#### Scenario: 追加歌单到队尾

- **WHEN** 歌单 Road 含 a、b 且队列已有 c，用户运行 `music-tui --queue-playlist Road`
- **THEN** 队列变为 c、a、b 并打印 `Queued 2 tracks from Road`
- **WHEN** 再次运行同一命令
- **THEN** 打印 `Queued 0 tracks from Road` 且队列不变

#### Scenario: 歌单插入队头

- **WHEN** 歌单 Road 含 a、b 且队列已有 [c, a]，用户运行 `--queue-playlist-next Road`
- **THEN** 队列变为 b、c、a 并打印 `Queued 1 tracks from Road`

#### Scenario: 收藏与错误

- **WHEN** 收藏集合含 a 且用户运行 `--queue-playlist FAVORITES`
- **THEN** a 加入队列并打印 `Queued 1 tracks from Favorites`
- **WHEN** 歌单 Missing 不存在
- **THEN** 标准错误输出可读错误并以 1 退出

### Requirement: 重复曲目报告命令行

命令行 SHALL 支持 `--duplicate-report`：打开本地数据库后按与歌单去重相同的歌曲身份（小写显示艺术家、专辑、标题）对全部曲目分组，仅输出含 2 条及以上曲目的组，每组一行 `<艺术家><TAB><专辑><TAB><标题><TAB><数量><TAB><最佳格式>`（组按艺术家、专辑、标题升序；最佳格式为组内音质最高曲目的格式，同音质取先出现者），最后打印 `<N> duplicate groups`（无重复为 `0 duplicate groups`）并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 报告重复组

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本，另有若干不重复曲目，用户运行 `music-tui --duplicate-report`
- **THEN** 输出一行包含该歌曲艺术家、专辑、标题、`2` 与 `FLAC`
- **AND** 最后一行打印 `1 duplicate groups` 并退出 0

#### Scenario: 无重复与冲突

- **WHEN** 曲库没有重复歌曲时运行 `--duplicate-report`
- **THEN** 只打印 `0 duplicate groups` 并退出 0
- **WHEN** 同时传入 `--duplicate-report` 与 `--duplicate-report-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 重复曲目报告 JSON 命令行

命令行 SHALL 支持 `--duplicate-report-json`：输出 JSON 数组（无重复为 `[]`），每项含 `artist`、`album`、`title`、`best_format` 与 `tracks`（组内曲目数组，每项含 `id`、`artist`、`title`、`album`、`path`、`format`、`duration_ms`、`size_bytes`，按曲库默认顺序排列）；分组身份、组排序与 `best_format` 规则同 `--duplicate-report`。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出重复报告 JSON

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本（ID 为 a 与 b），用户运行 `music-tui --duplicate-report-json`
- **THEN** 输出 1 项，`best_format` 为 `FLAC`，`tracks` 含 2 个对象且各自带 id、artist、title、album、path、format、duration_ms、size_bytes
- **AND** 退出码为 0

#### Scenario: 空报告

- **WHEN** 曲库没有重复歌曲时运行 `--duplicate-report-json`
- **THEN** 输出 `[]` 并退出 0

### Requirement: 封面缓存查看命令行

命令行 SHALL 支持 `--cover-cache-info`：打开本地数据库后检查封面缓存目录（`~/.cache/music-tui/covers/`，遵循 `XDG_CACHE_HOME`），向标准输出打印 `Cover cache: N files, X`（N 为目录下普通文件数量，X 为这些文件大小合计的可读表示，单位 B / KB / MB / GB，如 `1.5 KB`），空或缺失目录打印 `Cover cache: 0 files, 0 B`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 统计封面缓存

- **WHEN** 封面缓存目录含 2 个文件（各 1 字节），用户运行 `music-tui --cover-cache-info`
- **THEN** 打印 `Cover cache: 2 files, 2 B` 并退出 0

#### Scenario: 空缓存与冲突

- **WHEN** 封面缓存目录为空或不存在时运行 `--cover-cache-info`
- **THEN** 打印 `Cover cache: 0 files, 0 B` 并退出 0
- **WHEN** 同时传入 `--cover-cache-info` 与 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理封面缓存命令行

命令行 SHALL 支持 `--clear-cover-cache`：删除封面缓存目录下的全部普通文件（保留子目录），向标准输出打印 `Cleared N cover cache entries`（N 为删除文件数），退出 0；配合 `--dry-run` 时 SHALL NOT 删除任何文件，只打印 `Would clear N cover cache entries` 并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 清理封面缓存

- **WHEN** 封面缓存目录含 3 个文件与 1 个子目录，用户运行 `music-tui --clear-cover-cache`
- **THEN** 3 个文件被删除、子目录保留，打印 `Cleared 3 cover cache entries` 并退出 0

#### Scenario: 试运行预览

- **WHEN** 封面缓存目录含 2 个文件，用户运行 `music-tui --clear-cover-cache --dry-run`
- **THEN** 打印 `Would clear 2 cover cache entries` 并退出 0
- **AND** 两个文件仍然存在

### Requirement: 数据路径命令行

命令行 SHALL 支持 `--paths`：打开本地数据库后逐行打印 `data_dir<TAB><数据目录>`、`db_path<TAB><数据库文件>`、`cover_cache_dir<TAB><封面缓存目录>`、`lyrics_cache_dir<TAB><歌词缓存目录>` 与 `music_dir<TAB><设置中的音乐目录或空>`，路径遵循 `XDG_DATA_HOME` / `XDG_CACHE_HOME`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改设置。

#### Scenario: 打印路径

- **WHEN** 用户设置 `XDG_DATA_HOME=/tmp/d`、`XDG_CACHE_HOME=/tmp/c` 且未设置音乐目录，运行 `music-tui --paths`
- **THEN** 输出五行依次为 `data_dir<TAB>/tmp/d/music-tui`、`db_path<TAB>/tmp/d/music-tui/music-tui.db`、`cover_cache_dir<TAB>/tmp/c/music-tui/covers`、`lyrics_cache_dir<TAB>/tmp/c/music-tui/lyrics`、`music_dir<TAB>`
- **AND** 退出码为 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--paths` 与 `--paths-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 数据路径 JSON 命令行

命令行 SHALL 支持 `--paths-json`：输出一个 JSON 对象，含字符串字段 `data_dir`、`db_path`、`cover_cache_dir`、`lyrics_cache_dir` 与 `music_dir`（设置未提供音乐目录时为空字符串），路径遵循 `XDG_DATA_HOME` / `XDG_CACHE_HOME`，退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出路径 JSON

- **WHEN** 用户已设置音乐目录 `/music/lib` 并运行 `music-tui --paths-json`
- **THEN** 输出可解析的 JSON 对象，五个字段均为字符串且 `music_dir` 为 `/music/lib`
- **AND** `db_path` 以 `/music-tui.db` 结尾

### Requirement: 会话状态命令行

命令行 SHALL 支持 `--session`：打开本地数据库后打印已保存的播放会话摘要，逐行输出 `Last track: <艺术家 - 标题> (<路径>)`（未保存曲目或曲目已不在曲库时为 `Last track: -`）、`Position: H:MM:SS`、`Was playing: yes|no`、`Volume: <数值>`（未保存音量为 `-`）、`Play mode: <数字>`、`Lo-fi: <数字>`、`Chip options: <值或->` 与 `Queue: N tracks`（持久化队列条目数），退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 无保存会话

- **WHEN** 设置中没有任何会话字段，用户运行 `music-tui --session`
- **THEN** 输出包含 `Last track: -`、`Volume: -` 与 `Queue: 0 tracks` 并退出 0

#### Scenario: 打印已保存会话

- **WHEN** 设置含 `last_track_id`（对应曲目 a，艺术家 X，标题 Alpha）、`last_position_ms` 为 65000、`was_playing` 为 `yes`、`volume` 为 `0.8`，用户运行 `--session`
- **THEN** 输出包含 `Last track: X - Alpha (/m/a.mp3)`、`Position: 0:01:05`、`Was playing: yes` 与 `Volume: 0.8`

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--session` 与 `--session-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

#### Scenario: 输出本地浏览层级

- **WHEN** 设置含 `Local view: genres` 对应的 `local_view=genres` 且用户运行 `music-tui --session`
- **THEN** 输出 `Local view: genres`
- **WHEN** 未保存 `local_view` 或值非法
- **THEN** 输出 `Local view: tracks`

### Requirement: 会话状态 JSON 命令行

命令行 SHALL 支持 `--session-json`：输出一个 JSON 对象，含 `last_track_id`（字符串）、`last_track`（`{id, artist, title, path}` 或未保存 / 曲目不在曲库时为 `null`）、`position_ms`（整数）、`was_playing`（布尔）、`volume`（数字或未保存时为 `null`）、`play_mode`（整数）、`retro_idx`（整数）、`chip8_options`（字符串）、`queue_count`（整数）与 `local_view`（`tracks` / `albums` / `artists` / `genres`，未保存或非法时为 `tracks`）。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出会话 JSON

- **WHEN** 设置含曲目 a 的会话字段且曲目仍在曲库，用户运行 `music-tui --session-json`
- **THEN** 输出可解析的 JSON 对象，`last_track` 为含 id、artist、title、path 的对象，`was_playing` 为布尔值
- **AND** 未保存音量时 `volume` 为 `null`，未保存曲目时 `last_track` 为 `null`

#### Scenario: 输出本地浏览层级

- **WHEN** 设置含 `local_view=artists` 时用户运行 `music-tui --session-json`
- **THEN** `local_view` 为 `artists`
- **WHEN** 未保存 `local_view` 或值非法
- **THEN** `local_view` 为 `tracks`

### Requirement: 历史与统计命令行条数限制

命令行 SHALL 支持 `--limit <N>` 修饰旗标，可配合 `--history`、`--history-json`、`--top-played`、`--top-played-json` 以及只读列表模式 `--list-tracks`（含 `--export-out` 导出）、`--list-tracks-json`、`--search`（含 `--export-out` 导出）、`--search-json`、`--queue-tracks`、`--queue-json`、`--playlist-tracks`、`--playlist-tracks-json` 使用：只输出（及导出）排序 / 过滤后的前 N 条（N 为正整数），摘要计数与 JSON 数组为截断后的数量；未提供时行为不变。N 非正整数、`--limit` 未搭配上述模式或与其他一次性模式同用时 SHALL 以退出码 2 退出并输出可读错误；SHALL NOT 修改持久化数据。

#### Scenario: 限制最近播放条数

- **WHEN** 最近播放历史含 3 首曲目，用户运行 `music-tui --history --limit 2`
- **THEN** 只输出 2 行曲目与 `2 history entries` 并退出 0
- **WHEN** 用户运行 `--history-json --limit 2`
- **THEN** JSON 数组含 2 项

#### Scenario: 排序后截断与导出

- **WHEN** 用户运行 `music-tui --top-played --sort-by-field title --limit 1 --export-out /tmp/t.m3u`
- **THEN** `/tmp/t.m3u` 仅含按标题排序后的第一首曲目，并打印 `Exported 1 tracks to /tmp/t.m3u`

#### Scenario: 列表模式截断

- **WHEN** 用户运行 `--list-tracks --limit 1`、`--list-tracks-json --limit 1`、`--search "s:X" --limit 1`、`--queue-tracks --limit 1` 或 `--playlist-tracks Road --limit 1`
- **THEN** 只输出第一条曲目，摘要计数为 1（`1 tracks` / `Matched 1 tracks`），JSON 数组含 1 项并退出 0
- **WHEN** 用户运行 `--list-tracks --sort-by title --limit 1 --export-out /tmp/one.m3u`
- **THEN** `/tmp/one.m3u` 仅含排序后的第一首曲目并打印 `Exported 1 tracks to /tmp/one.m3u`

#### Scenario: 非法条数

- **WHEN** 用户传入 `--history --limit 0`、`--history --limit -1`、`--limit 2`（未搭配模式）、`--stats --limit 2` 或 `--search-queue x --limit 2`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 数据库完整性检查命令行

命令行 SHALL 支持 `--check-db`：打开本地数据库后执行完整性检查，健康时打印 `Database OK` 及 `Tracks: N`、`Playlists: N`（不含内置收藏）、`History: N`、`Settings: N` 摘要并退出 0；发现损坏时逐行打印 `Corrupt: <消息>` 并退出 1。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 健康数据库

- **WHEN** 数据库含 3 首曲目、1 个自建歌单、2 条历史与 5 个设置项，用户运行 `music-tui --check-db`
- **THEN** 输出 `Database OK`、`Tracks: 3`、`Playlists: 1`、`History: 2`、`Settings: 5` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--check-db` 与 `--check-db-json` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 数据库完整性检查 JSON 命令行

命令行 SHALL 支持 `--check-db-json`：输出 JSON 对象，含 `ok`（布尔）、`messages`（字符串数组，健康时为空数组）、`tracks`、`playlists`（不含内置收藏）、`history` 与 `settings`（整数）。健康时退出 0；发现损坏时仍输出该 JSON 对象（`ok` 为 `false`、`messages` 列出问题）并以 1 退出。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出检查 JSON

- **WHEN** 数据库健康且含 2 首曲目，用户运行 `music-tui --check-db-json`
- **THEN** 输出可解析 JSON，`ok` 为 `true`、`messages` 为 `[]`、`tracks` 为 2，退出 0

#### Scenario: 损坏时仍输出 JSON

- **WHEN** 完整性检查发现问题
- **THEN** 输出 `ok` 为 `false` 且 `messages` 非空的 JSON 对象并以 1 退出

### Requirement: Scrobble 导出命令行

命令行 SHALL 支持 `--scrobble-export`：打开本地数据库后读取播放历史（每曲最近一次播放），按播放时间从旧到新排序，每行打印 `艺术家<TAB>标题<TAB>专辑<TAB>播放时间`（UTC RFC3339，未知时间为 `-`，艺术家为空回退专辑艺术家），最后打印 `<N> plays`（空历史为 `0 plays`）并退出 0。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI、初始化音频或修改任何数据。

#### Scenario: 导出历史记录

- **WHEN** 播放历史含曲目 a（艺术家 X，标题 Alpha，专辑 empty）于 2026-01-01T00:00:00Z 与曲目 c 于 2026-01-02T00:00:00Z，用户运行 `music-tui --scrobble-export`
- **THEN** 先输出 a 的记录 `X<TAB>Alpha<TAB><TAB>2026-01-01T00:00:00Z`，再输出 c 的记录
- **AND** 最后打印 `2 plays` 并退出 0

#### Scenario: 空历史与冲突

- **WHEN** 没有任何播放历史时运行 `--scrobble-export`
- **THEN** 只打印 `0 plays` 并退出 0
- **WHEN** 同时传入 `--scrobble-export` 与 `--scrobble-export-json` 或 `--history`
- **THEN** 以 2 退出并输出可读错误

### Requirement: Scrobble 导出 JSON 命令行

命令行 SHALL 支持 `--scrobble-export-json`：按播放时间从旧到新输出 JSON 数组（空历史为 `[]`），每项含 `artist`、`title`、`album` 与 `played_at`（UTC RFC3339 或 `null`）。该模式与其他一次性模式互斥（退出 2）；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出 Scrobble JSON

- **WHEN** 播放历史含 2 首曲目，用户运行 `music-tui --scrobble-export-json`
- **THEN** 输出可解析的 JSON 数组且 2 项按 `played_at` 升序排列，每项含 artist、title、album、played_at
- **WHEN** 历史为空时运行
- **THEN** 输出 `[]` 并退出 0

### Requirement: Shell 补全脚本命令行

命令行 SHALL 支持 `--completion <shell>`：当 `shell` 为 `bash`、`zsh` 或 `fish` 时，向标准输出打印使用程序当前全部受支持选项生成的该 shell 补全脚本（包含 `--help` 列出的每个 `--flag`），退出 0，且 SHALL NOT 打开数据库、启动 TUI 或初始化音频。`shell` 缺失、空白或不属于上述三种时 SHALL 以退出码 2 退出并输出可读错误；与其他一次性模式同用时以退出码 2 退出。

#### Scenario: 生成 bash 补全

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 标准输出包含 `complete -F _music_tui_complete music-tui` 与 `--stats`、`--queue-json` 等旗标
- **AND** 退出码为 0

#### Scenario: 生成 zsh 与 fish 补全

- **WHEN** 用户运行 `music-tui --completion zsh` 或 `--completion fish`
- **THEN** 输出分别包含 `#compdef music-tui` 与 `complete -c music-tui`，并列出全部长选项
- **AND** 退出码为 0

#### Scenario: 未知 shell 与模式冲突

- **WHEN** 用户运行 `music-tui --completion powershell`、`--completion`（缺少值）或 `--completion bash --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 按查询批量增删歌单曲目命令行

命令行 SHALL 支持 `--playlist-add-search <名称>` 与 `--playlist-remove-search <名称>` 并配合 `--query <查询>`：打开本地数据库后按与 `--search` 相同的查询语义与曲库顺序匹配曲目，`--playlist-add-search` 把尚未在歌单中的匹配曲目追加到歌单末尾，`--playlist-remove-search` 从歌单移除匹配的曲目；分别打印 `Added N tracks to <名称>` / `Removed N tracks from <名称>`（`favorites` 不区分大小写并显示为 `Favorites`）并退出 0。名称为空白、查询为空白、缺少 `--query` 或同时提供两个模式、与其他一次性模式同用时 SHALL 以退出码 2 退出；歌单不存在时 SHALL 输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 按查询添加曲目

- **WHEN** 歌单 Road 含曲目 a，曲库中查询 `s:X` 匹配 a 与 b，用户运行 `music-tui --playlist-add-search Road --query "s:X"`
- **THEN** b 追加到 Road 且打印 `Added 1 tracks to Road` 并退出 0
- **WHEN** 再次运行同一命令
- **THEN** 打印 `Added 0 tracks to Road` 且歌单不变

#### Scenario: 按查询移除曲目

- **WHEN** 歌单 Road 含 a 与 b，用户运行 `music-tui --playlist-remove-search Road --query "t:alpha"`
- **THEN** a 被移除且打印 `Removed 1 tracks from Road`

#### Scenario: 收藏与错误

- **WHEN** 用户运行 `--playlist-add-search FAVORITES --query "t:alpha"`
- **THEN** 匹配曲目加入收藏歌单并打印含 `Favorites`
- **WHEN** 歌单 Missing 不存在或 `--query` 为空白或单独出现
- **THEN** 歌单不存在以 1 退出，参数错误以 2 退出

### Requirement: 试运行支持的模式

提供 `--dry-run` 时，排序/重排类、歌单管理类与队列入队类写模式 SHALL 被接受并只打印含 `Would` 前缀的预览摘要后退出 0：`--sort-playlist`、`--shuffle-playlist`、`--copy-playlist`、`--merge-playlist`、`--rename-playlist`、`--dedupe-playlist`、`--dedupe-all-playlists`、`--queue-playlist`、`--queue-playlist-next`、`--queue-move`、`--queue-reverse`、`--sort-queue`、`--playlist-add-search`、`--playlist-remove-search`。各模式摘要文案见相应试运行需求。

#### Scenario: 支持的写模式被接受

- **WHEN** 用户分别运行 `--sort-playlist Road --sort-by title --dry-run`、`--copy-playlist Road --dry-run`、`--queue-playlist Road --dry-run`、`--rename-playlist Road --rename-to Highway --dry-run`
- **THEN** 每条命令均退出 0 并打印相应 `Would ...` 摘要且不修改数据

#### Scenario: 不支持的模式仍拒绝

- **WHEN** 用户运行 `--queue-tracks --dry-run`、`--stats --dry-run` 或 `--search a --dry-run`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 顺序变更模式试运行

命令行 SHALL 支持 `--dry-run` 配合 `--sort-playlist`、`--shuffle-playlist`、`--dedupe-playlist`、`--dedupe-all-playlists`、`--queue-move`、`--queue-reverse` 与 `--sort-queue` 使用。提供该旗标时 SHALL NOT 修改歌单顺序、歌单曲目、持久化队列或任何数据，只打印上表中的预览摘要并退出 0。歌单可用曲目不超过 1 首时排序与去重预览 SHALL 仍打印摘要（如 `Would sort 1 tracks in Road by title`、`Would deduplicate Road: remove 0 tracks`）。

#### Scenario: 歌单排序与随机重排试运行

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `music-tui --sort-playlist Road --sort-by title --dry-run`
- **THEN** 打印 `Would sort 3 tracks in Road by title` 并退出 0
- **AND** Road 的曲目顺序保持不变
- **WHEN** 用户运行 `music-tui --shuffle-playlist Road --dry-run`
- **THEN** 打印 `Would shuffle 3 tracks in Road` 并退出 0
- **AND** Road 的曲目顺序保持不变

#### Scenario: 去重试运行

- **WHEN** 歌单 Road 含 3 首曲目且其中 1 首与另一首为同一首歌，用户运行 `music-tui --dedupe-playlist Road --dry-run`
- **THEN** 打印 `Would deduplicate Road: remove 1 tracks` 并退出 0
- **AND** Road 仍含 3 首曲目
- **WHEN** 用户运行 `music-tui --dedupe-all-playlists --dry-run`
- **THEN** 每个歌单打印一行预览并在末行打印 `Would deduplicate P playlists: remove N tracks`，所有歌单曲目不变

#### Scenario: 队列顺序试运行

- **WHEN** 持久化队列为 [Alpha, Beta]，用户运行 `music-tui --queue-move /m/a.mp3 --to-index 1 --dry-run`
- **THEN** 打印 `Would move Alpha to position 2` 并退出 0
- **AND** 队列仍为 [Alpha, Beta]
- **WHEN** 用户运行 `music-tui --queue-reverse --dry-run`
- **THEN** 打印 `Would reverse 2 queued tracks` 并退出 0
- **AND** 队列顺序不变
- **WHEN** 用户运行 `music-tui --sort-queue --sort-by title --dry-run`
- **THEN** 打印 `Would sort 2 queued tracks` 并退出 0
- **AND** 队列顺序不变

#### Scenario: 校验保持

- **WHEN** `--queue-move /m/unknown.mp3 --to-index 0 --dry-run` 或 `--sort-playlist Missing --sort-by title --dry-run`
- **THEN** 向标准错误输出可读错误并以 1 退出

### Requirement: 歌单新建与变更试运行

命令行 SHALL 支持 `--dry-run` 配合 `--copy-playlist`、`--merge-playlist`、`--rename-playlist`、`--playlist-add-search` 与 `--playlist-remove-search` 使用。提供该旗标时 SHALL NOT 新建、重命名、追加或移除任何歌单与曲目，只打印预览摘要并退出 0。

#### Scenario: 复制试运行

- **WHEN** 歌单 Road 存在且尚无副本，用户运行 `music-tui --copy-playlist Road --dry-run`
- **THEN** 打印 `Would copy Road to Road (copy)` 并退出 0
- **AND** 歌单列表不包含 Road (copy)
- **WHEN** 用户再次运行同一命令（仍无副本）
- **THEN** 仍打印 `Would copy Road to Road (copy)`

#### Scenario: 合并试运行

- **WHEN** 歌单 Source 含 3 首曲目，用户运行 `music-tui --merge-playlist Source --into-playlist Target --dry-run`
- **THEN** 打印 `Would merge N tracks into Target`（N 为源歌单中目标尚不存在的曲目数）并退出 0
- **AND** Target 曲目数不变
- **WHEN** 目标歌单 Brand New 不存在时运行 `--merge-playlist Source --into-playlist "Brand New" --dry-run`
- **THEN** 打印 `Would merge 3 tracks into Brand New` 并退出 0 且不创建歌单

#### Scenario: 重命名试运行

- **WHEN** 歌单 Road 存在，用户运行 `music-tui --rename-playlist Road --rename-to Highway --dry-run`
- **THEN** 打印 `Would rename Road to Highway` 并退出 0
- **AND** 歌单 Road 仍以原名存在

#### Scenario: 按查询增删试运行

- **WHEN** 歌单 Road 含曲目 a，查询 `s:X` 匹配 a 与 b，用户运行 `--playlist-add-search Road --query "s:X" --dry-run`
- **THEN** 打印 `Would add 1 tracks to Road` 并退出 0
- **AND** Road 仍只含 a
- **WHEN** 歌单 Road 含曲目 a，用户运行 `--playlist-remove-search Road --query "t:alpha" --dry-run`
- **THEN** 打印 `Would remove 1 tracks from Road` 并退出 0
- **AND** Road 曲目不变

### Requirement: 队列入队试运行

命令行 SHALL 支持 `--dry-run` 配合 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>` 使用。提供该旗标时 SHALL NOT 修改持久化队列，只打印将加入的曲目数并退出 0。

#### Scenario: 歌单入队试运行

- **WHEN** 歌单 Road 含 2 首曲目且队列为空，用户运行 `music-tui --queue-playlist Road --dry-run`
- **THEN** 打印 `Would queue 2 tracks from Road` 并退出 0
- **AND** 持久化队列仍为空
- **WHEN** 队列已含 Road 的全部曲目时运行 `--queue-playlist-next Road --dry-run`
- **THEN** 打印 `Would queue 0 tracks from Road` 并退出 0

### Requirement: 缺失文件报告命令行

命令行 SHALL 支持 `--missing-files`：打开本地数据库后按曲库默认顺序检查每首曲目路径是否存在于文件系统，为每个缺失文件向标准输出打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空时回退专辑艺术家），最后打印 `<N> missing files` 并退出 0；全部存在或曲库为空时只打印 `0 missing files`。该模式只读，SHALL NOT 修改数据、启动 TUI 或初始化音频；与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取数据库失败时 SHALL 输出可读错误并以 1 退出；帮助输出 SHALL 列出该选项。

#### Scenario: 报告缺失文件

- **WHEN** 曲库含 3 首曲目，其中 2 首路径对应的文件已不存在，用户运行 `music-tui --missing-files`
- **THEN** 标准输出按曲库顺序打印这 2 首的 `艺术家<TAB>标题<TAB>路径` 行，末行打印 `2 missing files` 并退出 0

#### Scenario: 无缺失与冲突

- **WHEN** 曲库中全部文件都存在时运行 `--missing-files`
- **THEN** 只打印 `0 missing files` 并退出 0
- **WHEN** 用户同时提供 `--missing-files` 与 `--stats` 或 `--missing-files-json`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 缺失文件报告 JSON 命令行

命令行 SHALL 支持 `--missing-files-json`：输出 JSON 数组（无缺失或无曲目时为 `[]`），每项含 `id`、`artist`（为空回退专辑艺术家并清理标签）、`title`、`album`、`path`、`format`（未知为 `Unknown`）与 `duration_ms`，顺序与 `--missing-files` 相同，退出 0。该模式只读且与其他一次性模式互斥（退出 2）；读取数据库失败时输出可读错误并以 1 退出；帮助输出 SHALL 列出该选项。

#### Scenario: JSON 输出字段

- **WHEN** 曲库含缺失文件的曲目（标题 `Alpha`，艺术家 `X`，路径 `/m/a.mp3`），用户运行 `music-tui --missing-files-json`
- **THEN** 输出包含一项 `{"id":..., "artist":"X", "title":"Alpha", "album":"", "path":"/m/a.mp3", "format":"Unknown", "duration_ms":0}` 的 JSON 数组

#### Scenario: 无缺失

- **WHEN** 曲库中全部文件都存在时运行 `--missing-files-json`
- **THEN** 输出 `[]` 并退出 0

### Requirement: 队列保存为歌单唯一命名

命令行 `--save-queue-playlist <名称>` 在名称已存在或为保留名 `favorites`（不区分大小写）时 SHALL 自动追加 ` (2)`、` (3)` 后缀创建新歌单，并在输出 `Saved N tracks to <实际名称>` 中报告实际名称。

#### Scenario: 重名与保留名保存队列

- **WHEN** 已存在歌单 Saved 时运行 `--save-queue-playlist Saved`
- **THEN** 新歌单命名为 `Saved (2)` 并打印 `Saved N tracks to Saved (2)`
- **WHEN** 运行 `--save-queue-playlist favorites`
- **THEN** 新歌单命名为 `favorites (2)` 且内置收藏歌单不变

### Requirement: M3U 导出路径绝对化

命令行 SHALL 支持修饰旗标 `--absolute`：配合会写出 M3U 文件的模式（`--export-playlist`、`--search`（带 `--export-out`）、`--history`、`--top-played`、`--export-queue`、`--export-all-playlists`）时，导出的每条非空曲目路径 SHALL 经 `filepath.Abs` 规范化为绝对路径后写入文件，仅影响导出文件内容，SHALL NOT 修改数据库或持久化队列。单独出现或与不写出 M3U 的模式（如 `--stats`、`--queue-tracks`、`--playlist-add`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；帮助输出 SHALL 列出该选项。

#### Scenario: 绝对路径导出歌单

- **WHEN** 歌单 Road 含相对路径曲目 `music/a.mp3`，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --absolute`
- **THEN** `/tmp/road.m3u` 中该曲目路径为当前工作目录下的绝对路径
- **AND** 曲库与歌单中的原始路径保持不变

#### Scenario: 不支持的模式组合

- **WHEN** 用户运行 `--stats --absolute` 或单独运行 `--absolute`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 按查询导出歌单命令行

`--export-playlist <名称>` SHALL 支持修饰旗标 `--query <查询>`：仅把歌单中按与 `--search` 相同的查询语义匹配该查询的曲目按歌单顺序写入导出的 M3U，摘要 `Exported N tracks to <路径>` 的 N 为筛选后的数量；无匹配时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。`--query` 为空白、未配合 `--export-playlist` 且未配合 `--playlist-add-search` / `--playlist-remove-search` 时 SHALL 以退出码 2 退出；与 `--playlist-add-search` / `--playlist-remove-search` 同时提供时仍为参数错误（退出 2）。

#### Scenario: 按查询筛选导出

- **WHEN** 歌单 Road 含 Alpha 与 Beta，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --query "t:alpha"`
- **THEN** 导出文件只包含 Alpha，打印 `Exported 1 tracks to /tmp/road.m3u` 并退出 0

#### Scenario: 无匹配与非法组合

- **WHEN** 查询不匹配歌单中任何曲目时按查询导出
- **THEN** 导出文件只有 `#EXTM3U` 头并打印 `Exported 0 tracks to <路径>`
- **WHEN** 用户运行 `--export-playlist Road --query " "` 或 `--stats --query x`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理缺失文件曲目命令行

命令行 SHALL 支持一次性模式 `--prune-missing`：打开本地数据库后删除曲库中文件已不存在（`os.Stat` 失败或路径为空）的曲目，并沿用曲库同步的剪枝规则清理这些曲目在歌单、播放历史、累计统计与歌词偏移中的引用；打印 `Removed N missing tracks` 并退出 0（无缺失时 N 为 0 且数据库不变）。配合 `--dry-run` 时 SHALL NOT 修改数据库，只打印 `Would remove N missing tracks` 并退出 0。该模式与本规范中的其他一次性模式互斥（退出码 2 并输出可读错误）；数据库读写失败时输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 清理缺失曲目

- **WHEN** 曲库含文件存在的曲目与文件已删除的曲目，用户运行 `music-tui --prune-missing`
- **THEN** 缺失曲目从曲库、歌单引用、播放历史、累计统计与歌词偏移中移除，现存曲目保留，打印 `Removed 1 missing tracks` 并退出 0

#### Scenario: 试运行与无缺失

- **WHEN** 用户运行 `music-tui --prune-missing --dry-run`
- **THEN** 打印 `Would remove N missing tracks` 并退出 0，曲库与歌单均未改变
- **WHEN** 曲库中所有文件均存在
- **THEN** 打印 `Removed 0 missing tracks` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--prune-missing` 与 `--stats` 或 `--missing-files`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单比较 JSON 命令行

命令行 SHALL 支持 `--playlist-diff-json <源歌单>` 配合 `--against-playlist <另一歌单>` 与 `--common` / `--only-in-target`（比较语义、过滤与顺序与 `--playlist-diff` 一致）输出单个 JSON 对象：`source`、`target` 为解析后的歌单显示名（收藏为 `Favorites`），`mode` 为 `source_only`、`common` 或 `target_only`，`count` 为曲目数，`tracks` 每项字段同 `--playlist-tracks-json`（`id`、`artist`、`title`、`path`、`duration_ms`、`format`）。参数校验与 `--playlist-diff` 相同；与 `--playlist-diff` 或其他一次性模式同用退出 2；歌单不存在退出 1；不修改歌单。

#### Scenario: JSON 比较源歌单独有曲目

- **WHEN** 歌单 A 含 a、b、c，歌单 B 含 b、c、d，用户运行 `music-tui --playlist-diff-json A --against-playlist B`
- **THEN** 输出可解析 JSON，`source` 为 `A`、`target` 为 `B`、`mode` 为 `source_only`、`count` 为 1 且 `tracks[0].id` 为 `a`，退出 0

#### Scenario: 模式与空结果

- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --common`
- **THEN** `mode` 为 `common` 且 `count` 为 2
- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --only-in-target`
- **THEN** `mode` 为 `target_only` 且 `tracks[0].id` 为 `d`
- **WHEN** 两个歌单无交集且查询 `source_only`
- **THEN** `tracks` 为 `[]` 且 `count` 为 0

#### Scenario: 错误与互斥

- **WHEN** 任一歌单不存在
- **THEN** 以 1 退出并输出可读错误
- **WHEN** 用户同时传入 `--playlist-diff-json` 与 `--playlist-diff`、缺少 `--against-playlist` 或名字为空白
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列随机重排命令行

命令行 SHALL 支持一次性模式 `--shuffle-queue`：打开本地数据库后以与 TUI `queue.shuffle` 相同的 Fisher-Yates 语义随机重排持久化队列的全部条目（含已不在曲库的悬空 ID），写回队列并打印 `Shuffled N queued tracks` 后退出 0（N 为队列条目总数；空队列或仅 1 项为无操作但仍打印摘要）。配合 `--dry-run` 时 SHALL NOT 修改队列，只打印 `Would shuffle N queued tracks` 并退出 0。该模式与其他一次性模式互斥（退出码 2 并输出可读错误）；读写数据库失败时输出可读错误并以 1 退出且不修改队列；SHALL NOT 启动 TUI、初始化音频或修改歌单与播放状态。

#### Scenario: 随机重排持久化队列

- **WHEN** 持久化队列含 4 首曲目，用户运行 `music-tui --shuffle-queue`
- **THEN** 标准输出打印 `Shuffled 4 queued tracks` 并退出 0
- **AND** 队列条目集合与长度不变（顺序可能改变）

#### Scenario: 空队列与单项队列

- **WHEN** 队列为空或只有 1 个条目时运行 `--shuffle-queue`
- **THEN** 队列不变并分别打印 `Shuffled 0 queued tracks` / `Shuffled 1 queued tracks` 并退出 0

#### Scenario: 试运行与冲突

- **WHEN** 用户运行 `music-tui --shuffle-queue --dry-run`
- **THEN** 打印 `Would shuffle N queued tracks` 并退出 0，队列顺序不变
- **WHEN** 用户同时传入 `--shuffle-queue` 与 `--stats` 或 `--queue-reverse`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 本地歌词导出命令行

命令行 SHALL 支持 `--lyrics-export <路径>`：按清理后的路径查找曲库曲目，使用与 TUI 相同的本地歌词来源顺序（同目录 `.lrc`、`Lyrics/`、`lyrics/`、`.srt`、内嵌 USLT）解析歌词，只读且不访问在线来源或歌词缓存。同步歌词（任一行时间大于 0）每行输出 `[MM:SS.CC] 文本`，纯文本逐行输出原文，最后输出 `<N> lines`（无歌词仅输出 `0 lines`）并退出 0。路径为空白或与其他一次性模式同时提供时退出 2；路径不在曲库或歌词解析失败时输出可读错误并以 1 退出。帮助输出 SHALL 列出该选项。

#### Scenario: 导出同步歌词

- **WHEN** 曲目 `/m/a.mp3` 同目录存在 `a.lrc`，内容为 `[00:01.50]First` 与 `[01:02.00]Second`，用户运行 `music-tui --lyrics-export /m/a.mp3`
- **THEN** 标准输出依次打印 `[00:01.50] First`、`[01:02.00] Second` 与 `2 lines` 并退出 0

#### Scenario: 纯文本与无歌词

- **WHEN** 歌词文件只有纯文本行，运行 `--lyrics-export`
- **THEN** 逐行输出原文后打印 `<N> lines` 并退出 0
- **WHEN** 曲目没有任何本地歌词
- **THEN** 只打印 `0 lines` 并退出 0

#### Scenario: 错误与互斥

- **WHEN** 路径不在曲库时运行 `--lyrics-export /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 路径为空白或同时传入 `--lyrics-export-json`、`--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 本地歌词导出 JSON 命令行

命令行 SHALL 支持 `--lyrics-export-json <路径>`：输出单个 JSON 对象，含 `id`、`title`、`artist`（清理控制字符、为空回退专辑艺术家）、`path`、`synced`（任一行时间大于 0 为 true）与 `lines`（每项 `time_ms` 与 `text`；无歌词为 `[]`）。路径为空白或与其他一次性模式同时提供时退出 2；路径不在曲库或解析失败时退出 1；只读且不访问在线来源或歌词缓存。

#### Scenario: 导出同步歌词 JSON

- **WHEN** 同一同步歌词曲目运行 `music-tui --lyrics-export-json /m/a.mp3`
- **THEN** 输出可解析 JSON，`synced` 为 true，`lines[0]` 为 `{"time_ms":1500,"text":"First"}`，退出 0

#### Scenario: 无歌词 JSON 与错误

- **WHEN** 曲目没有本地歌词时运行 `--lyrics-export-json`
- **THEN** 输出 `"synced": false` 且 `"lines": []` 并退出 0
- **WHEN** 路径不在曲库
- **THEN** 标准错误输出可读错误并退出 1

### Requirement: 新建歌单预置曲目命令行

`--create-playlist <名称>` SHALL 支持配合可重复的 `--track <路径>`：先按 `--playlist-add` 相同规则解析并校验全部路径（任一路径空白、不受支持或不在曲库时退出 1 且不创建歌单），再以唯一命名规则创建歌单（重名追加 ` (2)`、` (3)` 等后缀；`favorites` 仍拒绝并以 1 退出），并把匹配曲目按参数顺序写入新歌单（重复路径对应的同一曲目只写入一次），向标准输出打印 `Created playlist <实际歌单名> (<N> tracks)` 并退出 0。不提供 `--track` 时行为与摘要 `Created playlist <实际歌单名>` 不变。名称为空白或与其他一次性模式（含 `--playlist-add` / `--playlist-remove`）同时提供时退出 2；`--track` 未配合 `--playlist-add`、`--playlist-remove` 或 `--create-playlist` 时退出 2。

#### Scenario: 新建歌单并写入曲目

- **WHEN** 曲库含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --create-playlist Road --track /m/a.mp3 --track /m/b.mp3`
- **THEN** 创建歌单 Road 并依次包含 a、b，标准输出打印 `Created playlist Road (2 tracks)` 并退出 0

#### Scenario: 重复路径与重名

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --track /m/a.mp3` 且已存在歌单 Road
- **THEN** 新歌单命名为 `Road (2)`，只包含一次 a，打印 `Created playlist Road (2) (1 tracks)` 并退出 0

#### Scenario: 未知路径与参数错误

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --track /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1，且不创建歌单 Road
- **WHEN** 用户单独传入 `--track /m/a.mp3`、或同时传入 `--create-playlist Road` 与 `--playlist-add Road --track /m/a.mp3`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单移动命令行

命令行 SHALL 支持 `--move-playlist <名称>` 配合 `--to-position <n>`：按 0 起始下标把非收藏歌单移动到显示顺序中的第 n 位（越界夹紧到 0 与末尾），打印 `Moved <名称> to position <1 起始位置>` 并以 0 退出；`--dry-run` 校验后打印 `Would move <名称> to position <位置>` 且不改动顺序。缺少或负数 `--to-position`、空白名称、移动内置收藏歌单或未知歌单 SHALL 以 1 或 2 退出并输出可读错误；该模式与其他一次性模式互斥（退出 2）。

#### Scenario: 移动到指定位置

- **WHEN** 非收藏歌单顺序为 A、B、C，用户运行 `music-tui --move-playlist C --to-position 0`
- **THEN** 顺序变为 C、A、B 并打印 `Moved C to position 1` 且退出 0

#### Scenario: 越界夹紧与干跑

- **WHEN** 顺序为 A、B、C，用户运行 `--move-playlist A --to-position 99 --dry-run`
- **THEN** 打印 `Would move A to position 3`，顺序保持 A、B、C

#### Scenario: 参数错误

- **WHEN** 用户传入 `--move-playlist A`（缺 `--to-position`）、`--to-position -1`、`--move-playlist favorites --to-position 0` 或与 `--stats` 同用
- **THEN** 以退出码 2 或 1 退出并输出可读错误，顺序不变

### Requirement: 队列去重命令行

命令行 SHALL 支持 `--dedupe-queue`：打开本地数据库后移除持久化队列中重复的曲目 ID，每首曲目保留首次出现的位置与顺序（悬空 ID 同样按首次保留），打印 `Removed N duplicate tracks from the queue` 并以 0 退出（无重复时 N 为 0 且队列不变）；`--dry-run` 打印 `Would remove N duplicate tracks from the queue` 且不写入。该模式 SHALL 由主程序作为一次性模式分发执行并退出，SHALL NOT 启动 TUI；与其他一次性模式互斥（退出码 2）。

#### Scenario: 去除重复队列条目

- **WHEN** 持久化队列为 a、b、a、c、b，用户运行 `music-tui --dedupe-queue`
- **THEN** 队列变为 a、b、c 并打印 `Removed 2 duplicate tracks from the queue` 且退出 0

#### Scenario: 无重复与干跑

- **WHEN** 队列为 a、ghost、a 且用户运行 `--dedupe-queue --dry-run`
- **THEN** 打印 `Would remove 1 duplicate tracks from the queue`，队列仍为 a、ghost、a

#### Scenario: 互斥

- **WHEN** 用户同时传入 `--dedupe-queue` 与 `--clear-queue` 或其他一次性模式
- **THEN** 以 2 退出并输出可读错误

### Requirement: 移除单条历史命令行

命令行 SHALL 支持可重复的 `--remove-history <路径>`：打开本地数据库后按清理后路径把匹配曲库曲目的条目从持久化播放历史中移除，打印 `Removed N history entries` 并以 0 退出（N 为实际移除的历史条目数）；未匹配曲库或不在历史中的路径 SHALL 静默跳过；累计播放统计 SHALL NOT 被修改。`--dry-run` 打印 `Would remove N history entries` 且不写入。空白路径或与其他一次性模式同用 SHALL 以 2 退出并输出可读错误；读写数据库失败时以 1 退出且不改动历史。

#### Scenario: 移除指定曲目的历史

- **WHEN** 播放历史含 a、b、c 且用户运行 `music-tui --remove-history /m/a.mp3 --remove-history /m/unknown.mp3`
- **THEN** 历史只剩 b、c 并打印 `Removed 1 history entries` 且退出 0，累计播放统计不变

#### Scenario: 干跑

- **WHEN** 用户运行 `--remove-history /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 history entries` 且历史不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-history ""` 或同时传入 `--remove-history /m/a.mp3` 与 `--clear-history`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单曲目移动命令行

命令行 SHALL 支持 `--move-playlist-track <歌单名> --track <路径> --to-position <n>`：把该歌单中路径匹配的曲目移动到 0 起始下标第 n 位（越界夹紧到 0 与末尾），打印 `Moved <标题> to position <1 起始位置>` 并以 0 退出；`--dry-run` 打印 `Would move <标题> to position <位置>` 且不改动顺序。歌单不存在、曲目不在曲库或不在歌单中 SHALL 以 1 退出并输出可读错误；缺少或多余 `--track`、缺少或负数 `--to-position`、空白歌单名或与其他一次性模式同用 SHALL 以 2 退出。

#### Scenario: 移动曲目到指定位置

- **WHEN** 歌单 Road 含曲目 a、b、c 且用户运行 `music-tui --move-playlist-track Road --track /m/c.mp3 --to-position 0`
- **THEN** 歌单顺序变为 c、a、b 并打印 `Moved Gamma to position 1` 且退出 0

#### Scenario: 干跑与越界夹紧

- **WHEN** 歌单顺序为 a、b、c 且用户运行 `--move-playlist-track Road --track /m/a.mp3 --to-position 99 --dry-run`
- **THEN** 打印 `Would move Alpha to position 3` 且歌单顺序保持 a、b、c

#### Scenario: 曲目不在歌单

- **WHEN** 曲库有曲目 `/m/x.mp3` 但不在歌单 Road 中，用户运行 `--move-playlist-track Road --track /m/x.mp3 --to-position 0`
- **THEN** 以 1 退出并输出可读错误且歌单不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--move-playlist-track Road --track /m/a.mp3`（缺 `--to-position`）、`--to-position -1`、两个 `--track` 或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队头入队命令行

命令行 SHALL 支持可重复的 `--queue-next <路径>` 与 `--import-queue-next <路径>`：前者把路径匹配的曲库曲目按参数顺序、后者把 M3U 文件中匹配的曲目按文件顺序（未知路径静默跳过）插入持久化队列头部，跳过已在队列中的曲目 ID，原队列条目保持原顺序紧随其后，打印 `Queued N tracks` 并以 0 退出；`--dry-run` 打印 `Would queue N tracks` 且不写入。`--queue-next` 的无效路径使整条命令以 1 退出且不写入；两模式与其他一次性模式及彼此互斥（退出 2）。

#### Scenario: 插入队头

- **WHEN** 持久化队列为 c（曲库含 a、b、c），用户运行 `music-tui --queue-next /m/a.mp3 --queue-next /m/b.mp3`
- **THEN** 队列变为 a、b、c 并打印 `Queued 2 tracks` 且退出 0

#### Scenario: 跳过已排队曲目

- **WHEN** 队列为 a、c 且用户运行 `--queue-next /m/a.mp3 --queue-next /m/b.mp3`
- **THEN** 队列变为 b、a、c 并打印 `Queued 1 tracks` 且退出 0

#### Scenario: M3U 导入队头与干跑

- **WHEN** M3U 含 `/m/b.mp3` 与未知路径，用户运行 `--import-queue-next q.m3u --dry-run`
- **THEN** 打印 `Would queue 1 tracks` 且队列不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--queue-next ""`、未知路径，或把 `--queue-next` 与 `--stats` / `--import-queue-next` 同用
- **THEN** 以退出码 2（参数错误）或 1（未知路径）退出并输出可读错误且队列不变

### Requirement: 曲库列表命令行

命令行 SHALL 支持 `--list-tracks` 与 `--list-tracks-json`：前者按曲库默认顺序打印每首曲目一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家）并以 `<N> tracks` 结尾；后者输出同顺序 JSON 数组（空曲库为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）。`--list-tracks` 可配合 `--export-out <路径>` 导出整库 M3U 并打印 `Exported N tracks to <路径>`（`--absolute` 写绝对路径）。两模式只读且与其他一次性模式互斥（退出 2）；数据库读失败以 1 退出。

#### Scenario: 文本列表

- **WHEN** 曲库含 X/Alpha（`/m/a.mp3`）与 Comp Artist/Gamma（`/m/c.mp3`），用户运行 `music-tui --list-tracks`
- **THEN** 输出两行 `艺术家<TAB>标题<TAB>路径` 与 `2 tracks` 并以 0 退出

#### Scenario: JSON 列表

- **WHEN** 空曲库时运行 `--list-tracks-json`
- **THEN** 输出 `[]` 并以 0 退出

#### Scenario: 导出整库 M3U

- **WHEN** 用户运行 `--list-tracks --export-out /tmp/all.m3u --absolute`
- **THEN** 写出包含全部曲目绝对路径的 M3U 文件并打印 `Exported 2 tracks to /tmp/all.m3u`

#### Scenario: 互斥

- **WHEN** 用户同时传入 `--list-tracks` 与 `--stats`、或 `--list-tracks-json` 与 `--list-tracks`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 队列入队扩展试运行

命令行 SHALL 允许 `--dry-run` 与 `--queue`、`--import-queue`、`--search-queue` 配合：预览不写入持久化队列，打印 `Would queue N tracks`（N 为跳过已排队 ID 后实际会追加的数量）并以 0 退出。`--queue` 路径无效或 M3U 不可读时仍以 1 退出并输出可读错误；`--dry-run` 与读模式（如 `--search`、`--queue-tracks`）同用仍以 2 退出。

#### Scenario: 预览队列入队

- **WHEN** 队列为 a 且用户运行 `music-tui --queue /m/a.mp3 --queue /m/b.mp3 --dry-run`
- **THEN** 打印 `Would queue 1 tracks` 并以 0 退出，队列仍为 a

#### Scenario: 预览导入与搜索入队

- **WHEN** 用户运行 `--import-queue q.m3u --dry-run` 或 `--search-queue "s:X" --dry-run`
- **THEN** 打印 `Would queue N tracks` 且队列不变

#### Scenario: 错误保留

- **WHEN** 用户运行 `--queue /m/missing.mp3 --dry-run` 或 `--search x --dry-run`
- **THEN** 分别以 1（未知路径）或 2（读模式不支持试运行）退出并输出可读错误

### Requirement: 歌单曲目查询过滤

命令行 SHALL 允许 `--playlist-tracks <名称> --query <查询>` 与 `--playlist-tracks-json <名称> --query <查询>`：按与 `--search` 相同的查询语义过滤歌单曲目并保持歌单顺序，文本输出格式与 `<N> tracks` 摘要、JSON 数组形状与 `--playlist-tracks-json` 一致（N 为过滤后的条数，无匹配为 `0 tracks` / `[]`）。`--query` 现可配合 `--export-playlist`、`--playlist-tracks`、`--playlist-tracks-json`、`--playlist-add-search`、`--playlist-remove-search` 与 `--create-playlist`；空白查询、未配对 `--query` 或与其他一次性模式混用 SHALL 以 2 退出。

#### Scenario: 过滤文本列表

- **WHEN** 歌单 Road 含 Alpha、Beta、Gamma 且用户运行 `music-tui --playlist-tracks Road --query "t:alp"`
- **THEN** 只输出 Alpha 行并以 `1 tracks` 结尾且退出 0

#### Scenario: 过滤 JSON 与无匹配

- **WHEN** 用户运行 `--playlist-tracks-json Road --query "zzz"`
- **THEN** 输出 `[]` 并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-tracks Road --query " "` 或 `--query x --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 曲库列表排序

命令行 SHALL 允许 `--list-tracks` 与 `--list-tracks-json` 配合 `--sort-by <字段>`（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`、`genre`）：按共享曲库排序语义对整库排序后再输出文本行 / JSON 数组 / M3U 导出（`--export-out`），摘要计数不变；`genre` 按曲风名升序且缺失曲风排最后；未给 `--sort-by` 时保持曲库默认顺序。未知 `--sort-by` 字段或与不支持的模式配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 标题排序列表

- **WHEN** 曲库含 Alpha、Beta、Gamma（默认顺序不同），用户运行 `music-tui --list-tracks --sort-by title`
- **THEN** 输出按标题排序的三行并以 `3 tracks` 结尾且退出 0

#### Scenario: 曲风排序列表

- **WHEN** 曲库含曲风为 Jazz、Rock 与缺失曲风的曲目，用户运行 `music-tui --list-tracks --sort-by genre`
- **THEN** 输出顺序为 Jazz、Rock、缺失曲风

#### Scenario: JSON 排序与导出

- **WHEN** 用户运行 `--list-tracks-json --sort-by title` 或 `--list-tracks --sort-by title --export-out /tmp/all.m3u`
- **THEN** JSON 数组 / M3U 文件按标题顺序包含全部曲目

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-tracks --sort-by nope` 或 `--sort-by title --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单新建与导入试运行

命令行 SHALL 接受 `--dry-run` 配合 `--create-playlist`、`--import-playlist`、`--import-all-playlists` 与 `--save-queue-playlist`：预览不创建或修改任何歌单，分别打印 `Would create playlist <唯一名>`（带 `--track` 时为 `Would create playlist <唯一名> (<N> tracks)`）、`Would import <N> tracks into <唯一名>`、`Would import <P> playlists (<N> tracks)`、`Would save <N> tracks to <唯一名>`，其中唯一名按真实执行的命名规则（含保留名 `favorites` 的 `(2)` 后缀族）解析。保留名、未知路径、不可读 M3U、非目录等运行期校验错误 SHALL 仍以 1 退出并输出可读错误且不写入。

#### Scenario: 预览新建歌单

- **WHEN** 已存在歌单 Road，用户运行 `--create-playlist Road --track /m/a.mp3 --dry-run`
- **THEN** 打印 `Would create playlist Road (2) (1 tracks)` 并退出 0，歌单列表不变

#### Scenario: 预览导入歌单

- **WHEN** M3U 含两首曲库曲目且用户运行 `--import-playlist q.m3u --dry-run`
- **THEN** 打印 `Would import 2 tracks into q` 且不创建歌单

#### Scenario: 预览保存队列与批量导入

- **WHEN** 队列含 2 首曲库曲目且用户运行 `--save-queue-playlist Saved --dry-run`，或目录含 2 个 M3U 文件时运行 `--import-all-playlists <dir> --dry-run`
- **THEN** 分别打印 `Would save 2 tracks to Saved` 与 `Would import 2 playlists (<N> tracks)`

#### Scenario: 校验错误保留

- **WHEN** 用户运行 `--create-playlist favorites --dry-run` 或 `--import-playlist /missing.m3u --dry-run`
- **THEN** 以 1 退出并输出可读错误且不写入

### Requirement: 设置与歌词偏移试运行

命令行 SHALL 接受 `--dry-run` 配合 `--set-setting <键>=<值>…` 与 `--lyrics-offset <路径> --offset-ms <毫秒>`：分别打印 `Would set <N> settings`（N 为去重后的键数）与 `Would set lyrics offset for <标题> to <带符号秒数>s` 并以 0 退出，不写入任何设置；未知路径等运行期校验 SHALL 仍以 1 退出且不写入。

#### Scenario: 预览写入设置

- **WHEN** 用户运行 `--set-setting volume=0.8 --set-setting volume=0.5 --set-setting a=1 --dry-run`
- **THEN** 打印 `Would set 2 settings` 且设置值不变

#### Scenario: 预览歌词偏移

- **WHEN** 曲库含路径 `/m/a.mp3`，用户运行 `--lyrics-offset /m/a.mp3 --offset-ms 1500 --dry-run`
- **THEN** 打印 `Would set lyrics offset for Alpha to +1.5s` 且不写入偏移

#### Scenario: 未知路径

- **WHEN** 用户运行 `--lyrics-offset /m/nope.mp3 --offset-ms 500 --dry-run`
- **THEN** 以 1 退出并输出可读错误

### Requirement: 新建歌单按查询预置曲目命令行

`--create-playlist <名称>` SHALL 支持修饰旗标 `--query <查询>`：按与 `--search` 相同的查询语义从曲库匹配曲目并保持曲库默认顺序，以唯一命名规则创建歌单（重名追加 ` (2)` 等后缀；`favorites` 拒绝并以 1 退出）后按匹配顺序写入全部匹配曲目（每首一次），打印 `Created playlist <实际歌单名> (<N> tracks)` 并退出 0；无匹配时创建空歌单并打印 `Created playlist <实际歌单名> (0 tracks)`。配合 `--dry-run` 时只打印 `Would create playlist <实际歌单名> (<N> tracks)` 并退出 0 且不改动数据库。同时提供 `--track` 与 `--query`、查询为空白或参数与其他一次性模式冲突时 SHALL 以 2 退出。

#### Scenario: 按查询预置曲目

- **WHEN** 曲库含 Alpha、Beta、Gamma，用户运行 `music-tui --create-playlist Road --query "t:alp"`
- **THEN** 创建歌单 Road 且仅含 Alpha，打印 `Created playlist Road (1 tracks)` 并退出 0

#### Scenario: 试运行与重名

- **WHEN** 已存在歌单 Road 且用户运行 `music-tui --create-playlist Road --query "s:X" --dry-run`
- **THEN** 打印 `Would create playlist Road (2) (<N> tracks)` 并退出 0，数据库中的歌单不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --query "s:X"` 或 `--create-playlist Road --query " "`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 搜索结果与歌单曲目列表排序命令行

命令行 SHALL 允许 `--search <查询>`、`--search-json <查询>`、`--search <查询> --export-out <路径>` 与 `--playlist-tracks <名称>`、`--playlist-tracks-json <名称>` 配合 `--sort-by <字段>`（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`）：先按各模式原有语义过滤（查询匹配 / `--query` 过滤歌单），再用共享曲库排序语义对结果排序，文本行与 `Matched N tracks` / `<N> tracks` 摘要、JSON 数组、导出的 M3U 均按排序后的顺序输出，`--limit` 截断发生在排序之后；未给 `--sort-by` 时保持曲库默认顺序 / 歌单原顺序。未知 `--sort-by` 字段或与不支持的模式（如 `--search-queue`、`--stats`）配对 SHALL 以 2 退出并输出可读错误，排序不得修改持久化数据。

#### Scenario: 搜索按标题排序

- **WHEN** 曲库含 X/Alpha、Y/Beta、Comp Artist/Gamma（默认顺序不同），用户运行 `music-tui --search "y:2000" --sort-by title` 能匹配多首曲目
- **THEN** 匹配结果按标题升序输出并以 `Matched N tracks` 结尾且退出 0

#### Scenario: 搜索 JSON 与导出排序

- **WHEN** 用户运行 `music-tui --search-json "s:X" --sort-by title` 或 `--search "y:2000" --sort-by title --export-out /tmp/s.m3u --limit 1`
- **THEN** JSON 数组按标题顺序排列；导出的 M3U 只含排序后的第一首曲目并打印 `Exported 1 tracks to /tmp/s.m3u`

#### Scenario: 歌单曲目过滤后排序

- **WHEN** 歌单 Road 含 Gamma、Beta、Alpha 且用户运行 `music-tui --playlist-tracks Road --sort-by title` 或 `--playlist-tracks-json Road --query "s:X" --sort-by duration`
- **THEN** 输出按指定字段排序后的曲目，摘要计数与 JSON 数组为排序后结果的条数，歌单原顺序不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--search x --sort-by nope`、`--search-queue x --sort-by title` 或 `--playlist-tracks Road --sort-by nope`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 列表与队列查询排序命令行

命令行 SHALL 允许 `--list-tracks`（含 `--export-out` 导出）、`--list-tracks-json` 配合 `--query <查询>`（按 `--search` 语义过滤后再 `--sort-by` 排序并按 `--limit` 截断，摘要计数为截断后数量），并允许 `--queue-tracks`、`--queue-json` 配合 `--query <查询>` 与 `--sort-by <字段>`：查询只保留仍在曲库且匹配的条目（JSON 不含 `missing` 条目），排序按共享字段把库内条目重排到原索引、缺失条目保持原位，`--limit` 截断最终输出。非法字段、空白查询或不支持的配对 SHALL 以 2 退出且不修改数据。

#### Scenario: 整库列表过滤排序

- **WHEN** 曲库含 X/Alpha、Y/Beta、Comp Artist/Gamma，用户运行 `--list-tracks --query "s:y" --sort-by title` 或 `--list-tracks-json --query "a" --sort-by title --limit 1`
- **THEN** 只输出匹配曲目（JSON 为截断后的 1 项），摘要计数与 JSON 数组为过滤排序截断后的数量并退出 0
- **WHEN** 用户运行 `--list-tracks --query "t:alp" --export-out /tmp/one.m3u`
- **THEN** `/tmp/one.m3u` 只含 Alpha 并打印 `Exported 1 tracks to /tmp/one.m3u`

#### Scenario: 队列列表过滤与排序

- **WHEN** 持久化队列含仍在曲库的 Beta、Alpha 与一个缺失 ID，用户运行 `--queue-tracks --query "s:y"` 或 `--queue-json --query "a"`
- **THEN** 只输出仍在曲库且匹配的条目，JSON 不含缺失条目并退出 0
- **WHEN** 用户运行 `--queue-tracks --sort-by title` 或 `--queue-json --sort-by title --limit 2`
- **THEN** 仍在曲库的条目按标题重排、缺失条目保持原索引位置，输出顺序与 `--sort-queue --sort-by title` 写回后的顺序一致并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-tracks --query " "`、`--queue-tracks --sort-by nope` 或 `--queue-json --query x --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 导出排序与截断命令行

命令行 SHALL 允许 `--export-playlist <名称>`（含 `--export-out`、`--query`、`--absolute`）配合 `--sort-by <字段>` 与 `--limit <N>`：先按查询过滤歌单曲目，再按共享曲库排序语义排序，最后截断为前 N 首，并把结果写成 M3U，打印 `Exported N tracks to <路径>`（N 为截断后条数）。`--export-queue <路径>` SHALL 同样接受 `--sort-by <字段>` 与 `--limit <N>`：排序只重排仍在曲库的条目并保持缺失条目槽位（与 `--sort-queue` 一致），M3U 只写出仍在曲库的条目，截断作用于写出条数。未知 `--sort-by` 字段、非正整数 `--limit` 或不支持的配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 歌单导出排序截断

- **WHEN** 歌单 Road 含按歌单顺序排列的 Gamma、Beta、Alpha，用户运行 `--export-playlist Road --export-out /tmp/top.m3u --sort-by title --limit 2`
- **THEN** `/tmp/top.m3u` 依次包含 Alpha、Beta 两首并打印 `Exported 2 tracks to /tmp/top.m3u` 且退出 0
- **WHEN** 用户运行 `--export-playlist Road --query "t:alp" --sort-by title --limit 1`
- **THEN** 导出文件只含 Alpha 并打印 `Exported 1 tracks to <路径>`

#### Scenario: 队列导出排序截断

- **WHEN** 持久化队列含 Alpha、缺失 ID、Beta，用户运行 `--export-queue /tmp/q.m3u --sort-by title` 或 `--export-queue /tmp/q.m3u --sort-by title --limit 1`
- **THEN** 未截断时文件含 Alpha、Beta 两首（缺失 ID 不写出）；截断时只含 Alpha 并打印 `Exported 1 tracks to /tmp/q.m3u`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--export-queue /tmp/q.m3u --sort-by nope`、`--export-playlist Road --limit 0` 或 `--export-playlist Road --sort-by title --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 批量导出过滤排序截断命令行

命令行 SHALL 允许 `--export-all-playlists`（含 `--export-dir`、`--absolute`）配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：对每个歌单先按查询过滤、再按共享曲库排序语义排序、最后截断为前 N 首，然后按既有命名与不覆盖规则写出各自的 M3U；过滤后无匹配的歌单 SHALL 仍写出仅含 `#EXTM3U` 头的文件，摘要 `Exported N playlists to <目录>` 不变。未知 `--sort-by` 字段、空白 `--query`、非正整数 `--limit` 或与不支持的模式配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 批量导出按查询过滤并排序截断

- **WHEN** 歌单 Road 含 Gamma、Beta、Alpha，用户运行 `--export-all-playlists --export-dir /tmp/out --query "a" --sort-by title --limit 2`
- **THEN** `/tmp/out` 下 Road 对应的 M3U 依次包含 Alpha、Beta 两首并按既有规则命名，打印 `Exported N playlists to /tmp/out` 并退出 0
- **WHEN** 某个歌单没有任何曲目匹配 `--query`
- **THEN** 仍为该歌单写出仅含 `#EXTM3U` 头的文件

#### Scenario: 参数错误

- **WHEN** 用户运行 `--export-all-playlists --sort-by nope`、`--export-all-playlists --query " "` 或 `--export-all-playlists --limit 0`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 整单入队与队列导出查询命令行

命令行 SHALL 允许 `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>` 配合 `--query <查询>`：只把歌单中按 `--search` 语义匹配查询的曲目按歌单顺序追加到队尾或插入队头，跳过已排队的 ID；`--dry-run` SHALL 打印 `Would queue N tracks from <名称>`（N 为实际会新增的条数）。`--export-queue <路径>` SHALL 接受 `--query <查询>`，只把持久化队列中仍在曲库且匹配查询的曲目写出（可再配合 `--sort-by` / `--limit` / `--absolute`），摘要为实际写出条数。空白查询、与不支持的模式配对或歌单不存在 SHALL 输出可读错误并以 1 或 2 退出。

#### Scenario: 按查询整单入队

- **WHEN** 歌单 Road 含 Beta、Alpha、Gamma，用户运行 `--queue-playlist Road --query "s:X" --dry-run` 或 `--queue-playlist-next Road --query "t:alp"`
- **THEN** 试运行打印 `Would queue 1 tracks from Road` 且队列不变；真实执行只把 Alpha 插到队头并打印 `Queued 1 tracks from Road`

#### Scenario: 按查询导出队列

- **WHEN** 持久化队列含 Alpha、Beta、Gamma，用户运行 `--export-queue /tmp/q.m3u --query "s:X"` 或 `--export-queue /tmp/q.m3u --query "a" --sort-by title --limit 1`
- **THEN** 导出文件只含匹配的曲目并打印 `Exported N tracks to /tmp/q.m3u`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--queue-playlist Road --query " "`、`--export-queue /tmp/q.m3u --query " "` 或 `--export-queue /tmp/q.m3u --query x --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 历史与统计查询过滤命令行

命令行 SHALL 允许 `--history`、`--history-json`、`--top-played`、`--top-played-json`（含 `--export-out` 导出）与 `--scrobble-export`、`--scrobble-export-json` 配合 `--query <查询>`：按与 `--search` 相同的查询语义过滤条目并保持原有默认顺序，再应用 `--sort-by-field` 与 `--limit`；文本行、`<N> history entries` / `<N> tracks` / `<N> plays` 摘要、JSON 数组与导出的 M3U 均为过滤后的结果。空白查询或与其他不支持的模式（如 `--queue-tracks --query x` 已支持除外）配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 过滤最近播放与导出

- **WHEN** 历史含 X/Alpha、Y/Beta，用户运行 `--history --query "s:X"`、`--history-json --query "t:bet"` 或 `--history --query "s:X" --export-out /tmp/h.m3u`
- **THEN** 只输出 / 导出匹配的条目，摘要计数为过滤后的数量并退出 0

#### Scenario: 过滤最常播放与 scrobble

- **WHEN** 用户运行 `--top-played --query "s:X" --limit 1`、`--top-played-json --query "t:alp"` 或 `--scrobble-export --query "s:X"`
- **THEN** 只输出匹配条目（再按 `--limit` 截断），`<N> plays` 为过滤后的条数并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--history --query " "` 或 `--top-played --query "x" --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌词偏移列表排序截断命令行

命令行 SHALL 允许 `--list-lyrics-offsets` 与 `--list-lyrics-offsets-json` 配合 `--limit <N>` 与 `--sort-by <字段>`：字段 SHALL 为 `path`（默认：有路径的条目按路径升序、孤儿键在后）、`offset`（偏移毫秒升序，相同则按路径 / track ID）或 `id`（track ID 升序）；排序后文本模式先跳过孤儿键再截断、JSON 模式直接截断为前 N 条，文本摘要 `<N> lyrics offsets` 与 JSON 数组长度为截断后的数量。未知字段、非正整数 `--limit` 或与分析 / 写入等不支持的模式配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 按偏移排序并截断

- **WHEN** 已保存三个歌词偏移（Alpha +1.5s、Beta -0.5s、Gamma +3.0s），用户运行 `--list-lyrics-offsets --sort-by offset --limit 2`
- **THEN** 依次输出 Beta（-0.5s）、Alpha（+1.5s）两行并以 `2 lyrics offsets` 结尾且退出 0
- **WHEN** 用户运行 `--list-lyrics-offsets-json --sort-by id`
- **THEN** JSON 数组按 track_id 升序排列全部条目

#### Scenario: 默认排序与 limit

- **WHEN** 用户运行 `--list-lyrics-offsets --limit 1`
- **THEN** 输出按路径排序后的第一条并打印 `1 lyrics offsets`

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-lyrics-offsets --sort-by nope`、`--list-lyrics-offsets-json --limit 0` 或 `--list-lyrics-offsets --sort-by offset --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌单列表排序截断命令行

命令行 SHALL 允许 `--list-playlists` 与 `--list-playlists-json` 配合 `--limit <N>` 与 `--sort-by <字段>`：字段 SHALL 为 `name`（名称不区分大小写升序，收藏歌单排最前）、`tracks`（曲目数降序，相同保持显示顺序）、`duration`（总时长降序，相同保持显示顺序）或 `added`（创建时间升序，相同保持显示顺序）；排序后截断为前 N 条，文本行与 JSON 数组均为排序截断后的结果；未给 `--sort-by` 时保持收藏在前的显示顺序。未知字段、非正整数 `--limit` 或与其他一次性模式配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 按曲目数排序并截断

- **WHEN** 收藏（1 首）、Road（3 首）与 Empty（0 首）存在，用户运行 `--list-playlists --sort-by tracks --limit 2`
- **THEN** 依次输出 Road 与收藏两行（曲目数降序）并以 0 退出
- **WHEN** 用户运行 `--list-playlists-json --sort-by name`
- **THEN** JSON 数组按名称升序排列（收藏仍排最前）全部歌单

#### Scenario: 默认顺序与 limit

- **WHEN** 用户运行 `--list-playlists --limit 1`
- **THEN** 只输出显示顺序的第一个歌单（收藏）并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-playlists --sort-by nope`、`--list-playlists-json --limit 0` 或 `--list-playlists --sort-by name --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 移除单曲统计命令行

命令行 SHALL 支持可重复的 `--remove-stats <路径>`：打开本地数据库后按清理后路径把匹配曲库且存在累计播放统计的曲目从累计播放统计中移除，打印 `Removed N play stats` 并以 0 退出（N 为实际移除的统计条目数）；未匹配曲库或没有统计的路径 SHALL 静默跳过；播放历史 SHALL NOT 被修改。`--dry-run` 打印 `Would remove N play stats` 且不写入。空白路径或与其他一次性模式同用 SHALL 以 2 退出并输出可读错误；读写数据库失败时以 1 退出且不改动统计。帮助输出 SHALL 列出该选项。

#### Scenario: 移除指定曲目的统计

- **WHEN** 统计含 a（2 次）、b（1 次），用户运行 `music-tui --remove-stats /m/a.mp3 --remove-stats /m/unknown.mp3`
- **THEN** 统计只剩 b 并打印 `Removed 1 play stats` 且退出 0，播放历史不变

#### Scenario: 干跑

- **WHEN** 用户运行 `--remove-stats /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 play stats` 且统计不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-stats ""` 或同时传入 `--remove-stats /m/a.mp3` 与 `--clear-stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 缺失文件列表过滤排序与截断

命令行 SHALL 允许 `--missing-files` 与 `--missing-files-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：先按与 `--search` 相同的查询语义筛选缺失曲目，再按 `title`、`artist`、`album`、`format`、`year`、`duration` 或 `added` 稳定排序（与曲库排序规则一致），最后只输出前 N 条；文本行的 `<N> missing files` 摘要、行内容与 JSON 数组均为处理后的结果，未提供时行为不变。非法字段、非正 `--limit`、空白查询或与其他不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读，不修改数据。

#### Scenario: 过滤排序并截断缺失文件

- **WHEN** 曲库有两首文件缺失的曲目（艺术家 X 与 Y）且用户运行 `music-tui --missing-files --query "s:X" --sort-by title --limit 1`
- **THEN** 只输出 X 的缺失曲目行，摘要为 `1 missing files`
- **WHEN** 用户运行 `--missing-files-json --query "s:X" --limit 1`
- **THEN** JSON 数组只含 1 个 X 的缺失曲目对象

#### Scenario: 参数错误

- **WHEN** 用户运行 `--missing-files --sort-by genre` 或 `--missing-files --limit 0` 或 `--missing-files --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 设置列表过滤排序与截断

命令行 SHALL 允许 `--list-settings` 与 `--list-settings-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：`--query` SHALL 使用与曲目搜索相同的分词规则（空白分隔词项 AND、双引号保留短语、字段前缀解析为词干），每个词项 SHALL 大小写不敏感地同时匹配设置键或值（全部词项都命中才保留）；`--sort-by` 取 `key`（默认，键升序）或 `value`（值升序，值相同按键升序）；`--limit <N>` 只保留前 N 项；文本行与 JSON 对象均为处理后的结果，未提供时行为不变。非法字段、非正 `--limit`、空白查询或与其他不支持的模式同用 SHALL 以退出码 2 退出。

#### Scenario: 过滤排序并截断设置

- **WHEN** 设置含 `volume=0.8`、`language=zh`、`lyrics_online=1`，用户运行 `music-tui --list-settings --query lyric --limit 1`
- **THEN** 只输出 `lyrics_online<TAB>1`
- **WHEN** 用户运行 `--list-settings --sort-by value --limit 2`
- **THEN** 按键值升序输出前 2 项

#### Scenario: 设置值短语与字段前缀

- **WHEN** 设置值为 `Night Drive` 且用户运行 `music-tui --list-settings --query '"night drive"'` 或 `--query t:drive`
- **THEN** 输出该设置行

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-settings --sort-by tracks` 或 `--list-settings --limit -1`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 歌单与歌词偏移列表查询过滤

命令行 SHALL 允许 `--list-playlists`、`--list-playlists-json`、`--list-lyrics-offsets`、`--list-lyrics-offsets-json` 配合 `--query <查询>`：`--query` SHALL 使用与曲目搜索相同的分词规则（空白分隔词项 AND、双引号保留短语、字段前缀解析为词干），歌单列表每个词项大小写不敏感地匹配歌单显示名（内置收藏显示为 `Favorites`）；歌词偏移列表每个词项大小写不敏感地匹配条目路径或曲目 ID 任一（孤立键仅匹配 ID）。过滤 SHALL 先于 `--sort-by` 与 `--limit`；文本模式的跳过孤立键与计数口径不变。空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读。

#### Scenario: 过滤歌单列表

- **WHEN** 歌单含 Favorites、Road、Late Night，用户运行 `music-tui --list-playlists --query night`
- **THEN** 只输出 `Late Night` 一行，计数与排序按过滤后结果

#### Scenario: 过滤歌词偏移

- **WHEN** 偏移条目路径为 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --list-lyrics-offsets-json --query "a.mp3"`
- **THEN** JSON 数组只含 `/m/a.mp3` 的条目

#### Scenario: 歌词偏移按 ID 或短语匹配

- **WHEN** 偏移条目的曲目 ID 含 `track-9` 且用户运行 `music-tui --list-lyrics-offsets --query s:track-9`
- **THEN** 输出该偏移条目

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-playlists --query " "` 或 `--list-lyrics-offsets --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 重复组报告过滤截断与 scrobble 限制

命令行 SHALL 允许 `--duplicate-report` 与 `--duplicate-report-json` 配合 `--query <查询>` 与 `--limit <N>`：保留组内任一成员曲目按 `--search` 搜索语义匹配查询的整组（组内成员、组排序与最佳格式规则不变），再按组数截断为前 N 组，文本末行 `<N> duplicate groups` 与 JSON 数组为过滤截断后的结果。命令行 SHALL 允许 `--scrobble-export` 与 `--scrobble-export-json` 配合 `--limit <N>`：在 `--query` 过滤后按从旧到新顺序只保留前 N 条，`<N> plays` 摘要与 JSON 数组随截断结果变化。非法字段或非正 `--limit`、空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读。

#### Scenario: 过滤重复组

- **WHEN** 曲库含重复组（Artist X）与非重复组，用户运行 `music-tui --duplicate-report --query "s:X" --limit 1`
- **THEN** 只输出匹配查询的第一组，末行为 `1 duplicate groups`
- **WHEN** 用户运行 `--duplicate-report-json --query "s:X" --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

#### Scenario: 限制 scrobble 导出

- **WHEN** 播放历史含 3 条记录，用户运行 `music-tui --scrobble-export --limit 2`
- **THEN** 只输出最早的 2 条记录，末行为 `2 plays`

### Requirement: 歌单反转命令行

命令行 SHALL 支持 `--reverse-playlist <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），把该歌单中仍在曲库的曲目顺序反转并以连续位置持久化，打印 `Reversed N tracks in <名称>` 并退出 0（N 为反向前的曲库内曲目数；空歌单或仅 1 首时顺序不变但仍打印摘要）。支持 `--dry-run`，只打印 `Would reverse N tracks in <名称>` 且不改动顺序。歌单不存在时 SHALL 以 1 退出并输出可读错误；空白名称或与其他一次性模式同用 SHALL 以 2 退出；不得启动 TUI、初始化音频或改动播放队列、历史与统计。帮助输出 SHALL 列出该选项。

#### Scenario: 反转歌单

- **WHEN** 歌单 Road 含 a、b、c 且用户运行 `music-tui --reverse-playlist Road`
- **THEN** 歌单顺序变为 c、b、a 并打印 `Reversed 3 tracks in Road` 且退出 0

#### Scenario: 干跑

- **WHEN** 用户运行 `music-tui --reverse-playlist Road --dry-run`
- **THEN** 打印 `Would reverse 3 tracks in Road` 且歌单顺序保持 a、b、c

#### Scenario: 参数错误与缺失歌单

- **WHEN** 歌单 Missing 不存在时运行 `--reverse-playlist Missing`，或传入 `--reverse-playlist ""`，或同时传入 `--reverse-playlist Road` 与 `--stats`
- **THEN** 缺失歌单以 1 退出，其余情况以 2 退出，且均输出可读错误

### Requirement: 歌单差异过滤排序与截断

命令行 SHALL 允许 `--playlist-diff` 与 `--playlist-diff-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：先计算差异集合（`source_only` / `common` / `target_only`），再按与 `--search` 相同的搜索语义过滤曲目，随后按 `title`、`artist_album`、`album`、`format`、`year`、`duration` 或 `added` 稳定排序，最后只保留前 N 首；文本行的计数摘要、JSON 的 `count` 与 `tracks` 数组均为处理后的结果，`source`、`target` 与 `mode` 不变，未提供修饰旗标时输出与现状完全一致。非法字段、非正 `--limit`、空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；两个模式保持只读。

#### Scenario: 过滤并截断差异曲目

- **WHEN** 歌单 A 含曲目 a、b、c 且歌单 B 含 b、c，用户运行 `music-tui --playlist-diff A --against-playlist B --query "s:X" --limit 1`
- **THEN** 只输出匹配查询的第一首仅源歌单曲目，摘要为 `1 tracks in A only`
- **WHEN** 用户运行 `--playlist-diff-json A --against-playlist B --common --sort-by title --limit 1`
- **THEN** JSON 对象 `mode` 为 `common`、`count` 为 1 且 `tracks` 只含排序后的第一首

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-diff A --against-playlist B --sort-by genre`，或 `--playlist-diff A --against-playlist B --limit 0`，或 `--playlist-diff A --against-playlist B --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 队列入队与创建歌单的排序截断

命令行 SHALL 允许 `--search-queue <查询>`、`--queue-playlist <名称>`、`--queue-playlist-next <名称>` 与 `--create-playlist <名称> --query <查询>` 配合 `--sort-by <字段>` 与 `--limit <N>`：查询过滤后的曲目先按曲库排序字段稳定排序，再只保留前 N 首，随后执行入队 / 建单；`--dry-run` 预览计数、`Queued N tracks` / `Queued N tracks from <名称>` / `Created playlist <名称> (N tracks)` 摘要与队列 / 歌单实际写入数量均为排序截断后的数量。非法字段、非正 `--limit` 或与其他不支持的模式同用 SHALL 以退出码 2 退出；`--create-playlist --track` 的路径顺序 SHALL NOT 受 `--sort-by` 影响（仍按参数顺序）。

#### Scenario: 排序后入队前两首

- **WHEN** 曲库含标题 Alpha、Bravo、Charlie 且查询 `s:X` 匹配三首，用户运行 `music-tui --search-queue "s:X" --sort-by title --limit 2`
- **THEN** 只把 Alpha、Bravo 按该顺序加入队列并打印 `Queued 2 tracks`

#### Scenario: 按歌单排序建单

- **WHEN** 歌单 Road 含 Beta、Alpha、Gamma 且用户运行 `music-tui --create-playlist Sorted --query "s:X" --sort-by title --limit 2 --dry-run`
- **THEN** 打印包含 `(2 tracks)` 的预览摘要且不改动数据库

#### Scenario: 参数错误

- **WHEN** 用户运行 `--search-queue x --sort-by nope` 或 `--queue-playlist Road --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 按查询增删歌单曲目的排序截断

命令行 SHALL 允许 `--playlist-add-search <名称>` 与 `--playlist-remove-search <名称>` 配合 `--sort-by <字段>` 与 `--limit <N>`：查询匹配的曲目先按曲库排序字段稳定排序并截断为前 N 首，再按该顺序尝试追加（跳过已在歌单的曲目）或移除（跳过不在歌单中的曲目）；`--dry-run` 的 `Would add/remove N tracks ...` 摘要与实际写入数量均为排序截断后的数量。非法字段、非正 `--limit` 或与其他不支持的模式同用 SHALL 以退出码 2 退出。

#### Scenario: 按标题排序后只追加前两首

- **WHEN** 曲库含 Alpha、Beta、Gamma 且查询 `s:X` 匹配三者，歌单 Road 为空，用户运行 `music-tui --playlist-add-search Road --query "s:X" --sort-by title --limit 2`
- **THEN** Road 只追加 Alpha、Beta 并打印 `Added 2 tracks to Road`

#### Scenario: 排序截断移除与试运行

- **WHEN** 歌单 Road 含 Alpha、Beta、Gamma，用户运行 `music-tui --playlist-remove-search Road --query "s:X" --sort-by title --limit 1 --dry-run`
- **THEN** 打印 `Would remove 1 tracks from Road` 且歌单不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-add-search Road --query x --sort-by nope` 或 `--playlist-remove-search Road --query x --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: M3U 导出试运行

命令行 SHALL 允许 `--dry-run` 配合 M3U 导出模式 `--export-playlist`、`--search --export-out`、`--list-tracks --export-out`、`--history --export-out`、`--top-played --export-out`、`--export-queue` 与 `--export-all-playlists`：提供该旗标时 SHALL NOT 创建或覆盖任何文件，按与真实导出相同的解析、过滤、排序与 `--limit` 截断结果向标准输出打印 `Would export N tracks to <路径>`（`--export-all-playlists` 打印 `Would export N playlists to <目录>`）并退出 0。运行期校验错误（如歌单不存在）仍以 1 退出并输出可读错误；`--dry-run` 单独出现或与不受支持的模式同用仍以退出码 2 退出。

#### Scenario: 歌单导出的试运行

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --limit 2 --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/road.m3u` 且不创建文件

#### Scenario: 队列与批量导出的试运行

- **WHEN** 队列含 2 首可解析曲目，用户运行 `--export-queue /tmp/q.m3u --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/q.m3u` 且不创建文件
- **WHEN** 存在 2 个歌单时运行 `--export-all-playlists --export-dir /tmp/out --dry-run`
- **THEN** 打印 `Would export 2 playlists to /tmp/out` 且目录中不新增文件

### Requirement: 同步与备份试运行

命令行 SHALL 允许 `--dry-run` 配合 `--sync`、`--export-backup` 与 `--import-backup`：`--sync --dry-run` 扫描音乐目录并与库内 mtime 比较，不解析音频、不改动数据库，打印 `Would sync: A added, U updated, R removed` 并退出 0；`--export-backup <路径> --dry-run` 校验目标可用后打印 `Would back up database to <路径>` 且不创建文件；`--import-backup <路径> --dry-run` 校验备份文件有效后打印 `Would restore database from <路径> (N tracks)` 且不替换数据库。无效目录、已存在的备份目标或损坏的备份文件仍以 1 退出并输出可读错误。

#### Scenario: 同步试运行

- **WHEN** 音乐目录有 1 个新文件，库内 1 条记录的文件已消失，用户运行 `--sync <目录> --dry-run`
- **THEN** 打印 `Would sync: 1 added, 0 updated, 1 removed` 且数据库内容不变

#### Scenario: 备份导出与恢复试运行

- **WHEN** 用户运行 `--export-backup /tmp/snap.db --dry-run`
- **THEN** 打印 `Would back up database to /tmp/snap.db` 且不创建文件
- **WHEN** 备份文件含 2 首曲目，用户运行 `--import-backup /tmp/snap.db --dry-run`
- **THEN** 打印 `Would restore database from /tmp/snap.db (2 tracks)` 且数据库文件不变

### Requirement: 收听统计命令行

命令行 SHALL 支持 `--listening-stats` 与 `--listening-stats-json`：从每次成功播放的追加日志按 UTC 日期聚合，输出总播放次数、总收听时长、最繁忙日期、按日期倒序的每日统计（`YYYY-MM-DD<TAB>次数<TAB>总时长`，JSON 数组 `days`）与播放次数最多的前 5 首曲目（JSON `top_tracks`）。两者 SHALL 支持 `--query <查询>` 只统计匹配曲目的播放，并支持 `--limit <N>` 截断每日统计行数（0 表示不限，前 5 首不受影响）。播放历史为空时文本输出计数为 0 且 `busiest_day` 为 `null`。

#### Scenario: 按日聚合

- **WHEN** 播放历史含同一曲目在 2026-12-30 播放 2 次、2026-12-31 播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出 `total_plays` 为 3、`busiest_day` 为 `2026-12-30`，每日统计按日期倒序含 `2026-12-31` 与 `2026-12-30` 两行

#### Scenario: 查询与截断

- **WHEN** 用户运行 `music-tui --listening-stats-json --query "s:miles" --limit 1`
- **THEN** JSON 中只统计艺术家匹配 miles 的曲目播放且 `days` 至多 1 项切点为最新日期

### Requirement: 收藏修改命令行模式

命令行 SHALL 支持 `--favorite <路径>`（可重复）把曲库曲目加入内置收藏歌单、`--unfavorite <路径>`（可重复）把曲目移出收藏歌单、`--clear-favorites` 清空收藏歌单曲目；三者 SHALL 支持 `--dry-run` 预览（`Would favorite N tracks` / `Would unfavorite N tracks` / `Would clear N favorites`），实际执行打印 `Favorited N tracks` / `Unfavorited N tracks` / `Cleared N favorites`；路径不在曲库时报错退出 1。新旗标 SHALL 归入 `--help` 的 Playlists 分组并与其他模式互斥。

#### Scenario: 收藏与取消收藏

- **WHEN** 曲库含 A、B 两首曲目，用户运行 `music-tui --favorite /music/a.mp3 /music/a.mp3`
- **THEN** 输出 `Favorited 1 tracks`，收藏仅含 A
- **AND** 再运行 `music-tui --unfavorite /music/a.mp3` 输出 `Unfavorited 1 tracks`，收藏为空

#### Scenario: 预览与清空

- **WHEN** 收藏含 2 首曲目，用户运行 `music-tui --clear-favorites --dry-run`
- **THEN** 输出 `Would clear 2 favorites` 且收藏不变
- **AND** 不带 `--dry-run` 时输出 `Cleared 2 favorites` 且收藏为空

### Requirement: 收藏列表命令行模式

命令行 SHALL 支持 `--list-favorites` 与 `--list-favorites-json` 列出内置收藏歌单曲目，文本 / JSON 结构与 `--playlist-tracks[-json]` 相同并支持 `--query` / `--sort-by` / `--limit`。收藏歌单为空或尚未创建时 SHALL 输出空结果并以退出码 0 结束，而不是报错。

#### Scenario: 空收藏列出

- **WHEN** 全新数据库没有任何收藏，用户运行 `music-tui --list-favorites-json`
- **THEN** 输出 `[]` 且退出码为 0

#### Scenario: 过滤收藏列表

- **WHEN** 收藏含匹配与不匹配查询的两首曲目，用户运行 `music-tui --list-favorites --query <查询>`
- **THEN** 只列出匹配的收藏曲目

### Requirement: 清空播放日志命令行模式

命令行 SHALL 支持 `--clear-play-log` 清空追加播放日志并打印 `Cleared N play-log entries`；配合 `--dry-run` SHALL 只打印 `Would clear N play-log entries` 而不删除。清空播放日志 SHALL NOT 影响最近播放历史、累计播放统计、曲库、歌单与设置。该模式 SHALL 归入 `--help` 的 History & stats 分组并与其他模式互斥（同时传入时以退出码 2 退出）。

#### Scenario: 清空播放日志

- **WHEN** 播放日志含 3 条记录，用户运行 `music-tui --clear-play-log`
- **THEN** 输出 `Cleared 3 play-log entries`，`--listening-stats-json` 的 `total_plays` 为 0，播放历史与累计统计保持不变

#### Scenario: 预览清空

- **WHEN** 播放日志含 3 条记录，用户运行 `music-tui --clear-play-log --dry-run`
- **THEN** 输出 `Would clear 3 play-log entries` 且播放日志仍有 3 条

#### Scenario: 与其他模式互斥

- **WHEN** 用户同时传入 `--clear-play-log` 与 `--clear-history`
- **THEN** 以退出码 2 退出并在标准错误输出互斥提示

### Requirement: 收听统计艺术家排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在每日统计与最常播放曲目之外输出播放次数最多的前 5 位艺术家排行：艺术家名称取曲目的艺术家（为空时回退到专辑艺术家并清理控制字符），按小写名称不区分大小写合并；无艺术家与专辑艺术家的曲目 SHALL NOT 计入排行。排行按播放次数降序、艺术家名称升序排列；文本模式每行输出 `Top artist: <艺术家><TAB><次数>`，JSON 输出 `top_artists` 数组（每项 `artist` 与 `plays`，无记录时为 `[]`）。`--query` 过滤曲目时排行 SHALL 只统计匹配曲目的播放。

#### Scenario: 文本排行

- **WHEN** 播放日志中 Miles 的曲目播放 1 次、Bill 的曲目播放 1 次、Miles 另一首曲目再播放 1 次（无查询）
- **THEN** 文本输出含 `Top artist: Miles<TAB>2` 与 `Top artist: Bill<TAB>1`，Miles 在前

#### Scenario: 空日志与 JSON

- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_artists": []`

### Requirement: 统计输出包含收藏数与播放日志条数

`--stats` 文本输出 SHALL 在播放历史条数之后包含 `Favorites: <N>` 与 `Play log entries: <N>` 两行；`--stats-json` SHALL 在既有字段之外包含整数字段 `favorites` 与 `play_log_entries`。`favorites` SHALL 为内置收藏歌单中的有效曲目数（无收藏时为 0），`play_log_entries` SHALL 为追加播放日志的总行数（`--clear-play-log` 后为 0）。其余既有输出字段与顺序 SHALL 保持不变。

#### Scenario: 文本统计包含新计数

- **WHEN** 曲库有 2 首曲目、其中 1 首已收藏且播放日志有 3 条记录，用户运行 `music-tui --stats`
- **THEN** 输出含 `Favorites: 1` 与 `Play log entries: 3`，位于 `Play history entries:` 之后

#### Scenario: JSON 统计包含新字段

- **WHEN** 同上状态用户运行 `music-tui --stats-json`
- **THEN** JSON 的 `favorites` 为 1、`play_log_entries` 为 3，且既有字段值不变

### Requirement: 收听统计 M3U 导出

命令行 SHALL 支持修饰旗标 `--listening-stats-export <路径>`，只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出）：把播放日志中仍有曲库记录的曲目（`--query` 生效时只含匹配曲目）按播放次数降序、标题升序、ID 升序写出为 M3U 文件并打印 `Exported N tracks to <路径>`；配合 `--dry-run` SHALL 只打印 `Would export N tracks to <路径>` 而不写文件。该模式 SHALL NOT 与其它一次性模式互斥计数冲突，但 `--listening-stats-export` 单独出现 SHALL 报错。

#### Scenario: 导出收听曲目

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次，用户运行 `music-tui --listening-stats --listening-stats-export /tmp/listen.m3u`
- **THEN** 输出 `Exported 2 tracks to /tmp/listen.m3u`，文件按 A、B 顺序包含两首曲目

#### Scenario: 预览与单独使用

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/listen.m3u` 且不创建文件
- **WHEN** 只传入 `--listening-stats-export /tmp/listen.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--listening-stats` 或 `--listening-stats-json`

### Requirement: 收听统计专辑排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在最常播放艺术家排行之后输出播放次数最多的前 5 张专辑：专辑名取曲目专辑（清理控制字符），艺术家取与艺术家排行相同的标签；按专辑名与艺术家（均小写）合并，专辑名为空的曲目不计入。排行按播放次数降序、专辑名升序、艺术家升序；文本每行输出 `Top album: <专辑><TAB><艺术家><TAB><次数>`，JSON 增加 `top_albums` 数组（字段 `artist`、`album`、`plays`，无排行时为 `[]`）。

#### Scenario: 文本与 JSON 专辑排行

- **WHEN** 播放日志中 Miles 的专辑 Kind 曲目播放 2 次、Bill 的专辑 Portrait 曲目播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Top album: Kind<TAB>Miles<TAB>2` 与 `Top album: Portrait<TAB>Bill<TAB>1`，Kind 在 Portrait 之前
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_albums": []`

#### Scenario: 过滤后专辑排行

- **WHEN** 用户运行 `music-tui --listening-stats --query s:bill`
- **THEN** 专辑排行仅包含 Bill 的专辑

### Requirement: 收听统计连续收听天数

`--listening-stats` 与 `--listening-stats-json` SHALL 在每日统计之外输出连续收听天数：当前连续天数 SHALL 为以今日（UTC）结束、每日至少一次播放的连续 UTC 天数（今日无播放则为 0），最长连续天数 SHALL 为全部有播放日期中最长的连续天数；空日志两者均为 0。文本模式在 `Busiest day:` 之后各输出 `Current streak: <标签>` 与 `Longest streak: <标签>`（1 天为 `1 day`，其余为 `N days`），JSON 增加整数字段 `current_streak` 与 `longest_streak`。

#### Scenario: 连续天数文本输出

- **WHEN** 播放日志在 2026-12-30、2026-12-31 与今日 UTC 各有播放，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Current streak: 3 days` 与 `Longest streak: 3 days`
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats`
- **THEN** 输出含 `Current streak: 0 days` 与 `Longest streak: 0 days`

#### Scenario: 仅昨日有播放与 JSON 字段

- **WHEN** 播放日志仅在昨日（UTC）有播放
- **THEN** `current_streak` 为 0 且 `longest_streak` 为 1

#### Scenario: 中断的最长连续

- **WHEN** 播放日志日期为连续两天与另一段单独一天且今日无播放
- **THEN** `current_streak` 为 0，`longest_streak` 为 2

### Requirement: 收听统计星期分布

`--listening-stats` 与 `--listening-stats-json` SHALL 输出按 UTC 星期统计的播放分布：固定 7 项（周一至周日，`weekday` 为 `Mon`..`Sun`，字段 `plays` 与 `duration_ms`）；无时间戳的播放不计入星期分布；`--query` 过滤生效时只统计匹配曲目。文本模式在每日统计行之后只输出有播放的星期行 `Weekday: <星期><TAB><次数><TAB><时长>`（周一在前）；JSON 增加 `weekdays` 数组，空日志为 7 项全 0。

#### Scenario: 文本星期分布

- **WHEN** 播放日志在 2026-12-30（周三）播放 2 次、2026-12-31（周四）播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Weekday: Wed<TAB>2<TAB>0:06:00` 与 `Weekday: Thu<TAB>1<TAB>0:02:00`，Wed 行在前且不出现 `Mon`

#### Scenario: JSON 星期分布与过滤

- **WHEN** 用户运行 `music-tui --listening-stats-json`
- **THEN** JSON 的 `weekdays` 含 7 项，首项 `weekday` 为 `Mon`，Wed 项 `plays` 为 2
- **WHEN** 追加 `--query s:bill`
- **THEN** 只有 Thu 项 `plays` 为 1，其余为 0

### Requirement: 收听统计时间窗口

命令行 SHALL 支持修饰旗标 `--listening-stats-days <N>`：`N` 必须为正整数且只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出）。窗口生效时 SHALL 只统计 UTC 日期在 `N-1` 天前当日零点至今日（今日计为第 1 天）之间的播放日志行，时间戳为零的行不计入；该窗口 SHALL 同时作用于文本统计、JSON 统计与 `--listening-stats-export` 导出，并与 `--query` 叠加。`N` 为 1 时只统计今日 UTC 的播放。

#### Scenario: 仅今日播放

- **WHEN** 播放日志含今日 UTC 2 次播放与 3 天前 1 次播放，用户运行 `music-tui --listening-stats --listening-stats-days 1`
- **THEN** 输出 `Total plays: 2`，不含 3 天前的播放

#### Scenario: 窗口叠加导出与查询

- **WHEN** 用户运行 `music-tui --listening-stats --listening-stats-days 7 --listening-stats-export /tmp/week.m3u`
- **THEN** 导出只包含最近 7 天内播放过的曲目
- **WHEN** 追加 `--query s:bill`
- **THEN** 统计与导出都只包含窗口内且匹配 Bill 的播放

#### Scenario: 非法参数

- **WHEN** 用户单独传入 `--listening-stats-days 7`、传入 `--listening-stats-days 0` 或非数字值
- **THEN** 以退出码 2 退出并在标准错误说明原因

### Requirement: 重复曲目报告最佳版本 M3U 导出

命令行 SHALL 支持修饰旗标 `--duplicate-report-m3u <路径>`，只能与 `--duplicate-report` 或 `--duplicate-report-json` 一起使用（否则以退出码 2 退出，空路径同样报错）：把报告中的每个重复组（遵守 `--query` 与 `--limit`）的最佳格式成员按报告顺序写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`；配合 `--dry-run` 时只打印 `Would export N tracks to <路径>` 而不写文件。无重复组时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。

#### Scenario: 导出最佳版本

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本，用户运行 `music-tui --duplicate-report --duplicate-report-m3u /tmp/best.m3u`
- **THEN** 输出 `Exported 1 tracks to /tmp/best.m3u`，文件只包含 FLAC 版本的路径
- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 1 tracks to /tmp/best.m3u` 且不创建文件

#### Scenario: 过滤与非法使用

- **WHEN** 用户追加 `--query` 只匹配其中一组
- **THEN** 导出只包含匹配组的最佳成员
- **WHEN** 用户单独传入 `--duplicate-report-m3u /tmp/best.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--duplicate-report` 或 `--duplicate-report-json`

### Requirement: 历史记录时间窗口

命令行 SHALL 支持修饰旗标 `--days <N>`：`N` 必须为正整数且只能与 `--history`、`--history-json`、`--scrobble-export` 或 `--scrobble-export-json` 一起使用（否则以退出码 2 退出）。窗口生效时这些模式 SHALL 只保留播放时间在最近 `N` 个 UTC 日内的历史条目（今日计为第 1 天，时间戳为零的条目排除），并在窗口结果之上再应用 `--query`、`--sort-by`、`--limit` 与 `--export-out` M3U 导出。

#### Scenario: 仅今日的历史记录

- **WHEN** 最近播放历史含今日 UTC 1 次播放与 10 天前 1 次播放，用户运行 `music-tui --history --days 1`
- **THEN** 输出只包含今日那条记录，最后一行打印 `1 history entries`
- **WHEN** 用户运行 `music-tui --history-json --days 7`
- **THEN** JSON 数组只包含窗口内的条目

#### Scenario: 爬虫导出窗口

- **WHEN** 用户运行 `music-tui --scrobble-export --days 7`
- **THEN** 只输出最近 7 天内的播放行并以对应条数结尾
- **WHEN** 用户运行 `music-tui --scrobble-export-json --days 7 --query s:bill`
- **THEN** 只输出窗口内且匹配 Bill 的条目

#### Scenario: 非法参数

- **WHEN** 用户单独传入 `--days 7`、传入 `--days 0` 或与 `--stats` 同用
- **THEN** 以退出码 2 退出并在标准错误说明原因

### Requirement: 补全脚本携带旗标说明

`--completion` 输出的补全脚本 SHALL 携带每个旗标的说明文字（取自旗标定义的使用说明，连续空白折叠为单个空格）：zsh 输出 `'--名称:说明'` 形式并转义引号与冒号；fish 输出 `complete -c music-tui -l 名称 -d '说明'` 并转义单引号与反斜杠；bash 保持仅输出 `--名称` 词表。输出顺序 SHALL 按旗标名称升序且对三种 shell 保持稳定。

#### Scenario: zsh 与 fish 含说明

- **WHEN** 用户运行 `music-tui --completion zsh`
- **THEN** 输出包含 `'--stats:print library statistics and exit'`
- **WHEN** 用户运行 `music-tui --completion fish`
- **THEN** 输出包含 `complete -c music-tui -l stats -d 'print library statistics and exit'`

#### Scenario: bash 保持词表

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 输出包含 `--stats` 且不包含 `--stats:`

### Requirement: 补全脚本提供枚举旗标的取值候选

`--completion` 输出的补全脚本 SHALL 为枚举型旗标提供静态取值候选：`--completion`（bash / zsh / fish）、`--sort-by`（added / album / artist_album / duration / format / genre / id / key / name / offset / path / title / tracks / value / year）与 `--sort-by-field`（album / artist / duration / format / genre / title / year）。bash 在当前词以上述旗标结尾时用 `compgen -W` 列出候选；zsh 用 `compadd --` 列出候选；fish 为该旗标输出 `-r -a '<候选列表>'` 补全行。候选顺序 SHALL 固定且去重。

#### Scenario: 三种 shell 的取值候选

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 脚本包含针对 `--completion` 的 `compgen -W "bash fish zsh"` 分支
- **WHEN** 用户运行 `music-tui --completion zsh`
- **THEN** 脚本包含 `--completion)` 分支并以 `compadd -- bash fish zsh` 提供候选
- **WHEN** 用户运行 `music-tui --completion fish`
- **THEN** 脚本包含 `complete -c music-tui -l completion -r -a 'bash fish zsh'`

#### Scenario: 排序字段候选包含曲风

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** `--sort-by-field` 的 `compgen -W` 候选包含 `genre` 且按字母序排列，`--sort-by` 候选同样包含 `genre`

### Requirement: 最常播放时间窗口

命令行修饰旗标 `--days <N>` SHALL 同样适用于 `--top-played` 与 `--top-played-json`：窗口生效时只保留最近一次播放在最近 `N` 个 UTC 日内（今日计为第 1 天，无最近播放时间的条目排除）的条目，并在窗口结果之上再应用 `--query`、`--sort-by-field`、`--limit` 与 `--export-out` M3U 导出。

#### Scenario: 仅今日播放过的曲目

- **WHEN** 累计播放统计中曲目 A 最近一次播放在今日 UTC、曲目 B 最近一次播放在 20 天前，用户运行 `music-tui --top-played --days 1`
- **THEN** 输出只包含曲目 A，最后一行打印 `1 tracks`
- **WHEN** 用户运行 `music-tui --top-played-json --days 30`
- **THEN** JSON 数组包含 A 与 B 两项

### Requirement: 播放日志原文查看

命令行 SHALL 支持只读模式 `--play-log` 与 `--play-log-json`（两者互斥且不能与其他模式同用，否则以退出码 2 退出）：按时间倒序列出追加播放日志中曲库仍存在的每一条播放记录（重复播放各占一条）。文本模式每条输出 `<played_at><TAB><艺术家><TAB><标题><TAB><专辑>`（时间为 UTC RFC3339，缺失为 `-`），最后一行输出 `<N> plays`；JSON 模式输出数组，每项含 `track_id`、`artist`、`title`、`album`、`path`、`duration_ms`、`format`、`played_at`（缺失为 `null`），空日志为 `[]`。两种模式 SHALL 支持 `--days <N>` 时间窗口、`--query <查询>` 过滤与 `--limit <N>` 截断；`--play-log` 文本在无记录时输出 `0 plays`。

#### Scenario: 列出全部播放记录

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次（较新在前），用户运行 `music-tui --play-log`
- **THEN** 输出 3 行按时间倒序的记录，最后一行打印 `3 plays`
- **WHEN** 用户运行 `music-tui --play-log-json --limit 2`
- **THEN** 输出 2 项 JSON，第一项为最近一次播放的曲目

#### Scenario: 窗口与查询叠加

- **WHEN** 用户运行 `music-tui --play-log --days 1`
- **THEN** 只输出今日（UTC）的播放记录
- **WHEN** 用户运行 `music-tui --play-log-json --query s:bill`
- **THEN** 只输出匹配 Bill 的播放记录

#### Scenario: 空日志与冲突

- **WHEN** 播放日志为空时运行 `music-tui --play-log`
- **THEN** 只打印 `0 plays`
- **WHEN** 同时传入 `--play-log` 与 `--play-log-json` 或 `--stats`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 播放日志 M3U 导出

命令行 SHALL 支持修饰旗标 `--play-log-m3u <路径>`，只能与 `--play-log` 或 `--play-log-json` 一起使用（否则或以空路径传入时以退出码 2 退出）：把 `--play-log` 列出的记录（遵守 `--days`、`--query` 与 `--limit`，按新到旧顺序，重复播放的曲目重复出现）写出为扩展 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`；配合 `--dry-run` 只打印 `Would export N tracks to <路径>` 而不写文件。无记录时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。

#### Scenario: 按播放顺序导出

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次（B 最新），用户运行 `music-tui --play-log --play-log-m3u /tmp/log.m3u`
- **THEN** 输出 `Exported 3 tracks to /tmp/log.m3u`，文件按 B、A、A 顺序包含三条条目

#### Scenario: 预览、过滤与非法使用

- **WHEN** 用户追加 `--dry-run`
- **THEN** 输出 `Would export 3 tracks to /tmp/log.m3u` 且不创建文件
- **WHEN** 用户追加 `--limit 1`
- **THEN** 只导出最近一条记录
- **WHEN** 用户单独传入 `--play-log-m3u /tmp/log.m3u`
- **THEN** 以退出码 2 退出并在标准错误说明需要 `--play-log` 或 `--play-log-json`

### Requirement: 歌单 CSV 导出

命令行 SHALL 支持修饰旗标 `--csv`，只能与 `--export-playlist <名称>` 或 `--playlist-tracks <名称>` 且同时提供 `--export-out <路径>` 时使用，且 SHALL NOT 与 `--absolute` 同用（否则以退出码 2 退出）：把（过滤、排序、截断后的）曲目写出为 UTF-8 CSV 文件并打印 `Exported N tracks to <路径>`（`--dry-run` 只打印 `Would export N tracks to <路径>`）。CSV SHALL 以 `artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path` 为表头，每首曲目一行（年份或音轨号缺失时为空串）；字段包含逗号、双引号或换行时 SHALL 用双引号包裹并把内部双引号转义为两个双引号。`--query`、`--sort-by` 与 `--limit` SHALL 照常生效。

#### Scenario: 导出 CSV 文件

- **WHEN** 歌单含 1 首曲目 Miles / Alpha / Kind（3 分钟），用户运行 `music-tui --export-playlist Road --export-out /tmp/road.csv --csv`
- **THEN** 输出 `Exported 1 tracks to /tmp/road.csv`，文件首行为表头，第二行为 `Miles,Alpha,Kind,,,0,MP3,180000,/m/a.mp3`

#### Scenario: 引号转义与预览

- **WHEN** 曲目标题为 `Hello, "World"` 时导出 CSV
- **THEN** 标题字段写作 `"Hello, ""World"""` 且整行含该转义字段
- **WHEN** 用户追加 `--dry-run`
- **THEN** 输出 `Would export N tracks to <路径>` 且不写文件

#### Scenario: 非法组合

- **WHEN** 用户单独传入 `--csv`、与 `--export-playlist Road`（无 `--export-out`）同用，或与 `--absolute` 同用
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 全导出模式 CSV 输出

修饰旗标 `--csv` SHALL 适用于所有曲目列表导出模式（`--list-tracks` / `--search` / `--history` / `--top-played` 配合 `--export-out`，`--export-queue`，`--export-all-playlists`，以及 `--listening-stats-export`、`--duplicate-report-m3u`、`--play-log-m3u` 路径旗标）。使用 `--csv` 时导出文件 SHALL 采用与歌单 CSV 相同的表头与 RFC 4180 转义规则，stdout 摘要行保持不变；`--export-all-playlists` SHALL 写出 `<名称>.csv`。未提供导出目标或与 `--absolute` 同用时 SHALL 以退出码 2 退出。

#### Scenario: 曲库与历史 CSV

- **WHEN** 用户运行 `music-tui --list-tracks --export-out /tmp/lib.csv --csv`
- **THEN** 输出 `Exported N tracks to /tmp/lib.csv`，文件以 CSV 表头开始且每首曲目一行
- **WHEN** 用户运行 `music-tui --history --export-out /tmp/h.csv --csv --limit 2`
- **THEN** 文件含表头与 2 行记录

#### Scenario: 统计与日志路径旗标 CSV

- **WHEN** 用户运行 `music-tui --listening-stats --listening-stats-export /tmp/s.csv --csv`
- **THEN** 写出 CSV 文件并打印 `Exported N tracks to /tmp/s.csv`
- **WHEN** 用户运行 `music-tui --play-log --play-log-m3u /tmp/p.csv --csv`
- **THEN** 写出 CSV 文件（重复播放各占一行）

#### Scenario: 批量歌单 CSV 与非法组合

- **WHEN** 用户运行 `music-tui --export-all-playlists --csv --export-dir /tmp/out`
- **THEN** 每个歌单写出 `.csv` 文件而非 `.m3u`
- **WHEN** 用户单独传入 `--csv` 或同时传入 `--csv --absolute` 与导出目标
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 收听统计曲风排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在最常播放专辑排行之后输出播放次数最多的前 5 个曲风：曲风名取曲目曲风标签（清理控制字符并去首尾空白），按曲风名（小写）合并，曲风为空的曲目不计入；排序为播放次数降序、曲风名（小写）升序、原写法升序。文本每行输出 `Top genre: <曲风><TAB><次数>`，JSON 增加 `top_genres` 数组（字段 `genre`、`plays`，无排行时为 `[]`）。

#### Scenario: 文本与 JSON 曲风排行

- **WHEN** 播放日志中 Miles 的曲目（曲风 Jazz）播放 2 次、Bill 的曲目（曲风 `jazz`）播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 在 `Top album:` 行之后输出 `Top genre: Jazz<TAB>3`，且没有第二个 jazz 行
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_genres": []`

#### Scenario: 过滤后曲风排行

- **WHEN** 用户运行 `music-tui --listening-stats --query s:bill`
- **THEN** 曲风排行仅包含 Bill 曲目的曲风并按其过滤后次数计数

### Requirement: 收听统计常听艺术家导出命令行

命令行 SHALL 支持修饰旗标 `--listening-stats-export-artists <路径>`，只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出），且 SHALL NOT 与 `--listening-stats-export` 同时提供（否则以退出码 2 退出）。触发时 SHALL 把常听艺术家排行中各艺术家的已播放曲目按艺术家排行顺序（同一艺术家内按播放次数降序、标题升序、ID 升序）写出为 M3U 文件，遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--csv`，并打印 `Exported N tracks to <路径>`；配合 `--dry-run` 只打印 `Would export N tracks to <路径>` 而不写文件；无排行时写出仅含 `#EXTM3U` 头的文件并退出 0。

#### Scenario: 导出常听艺术家曲目

- **WHEN** 播放日志中 Miles 的曲目播放 2 次、Bill 的曲目播放 1 次，用户运行 `music-tui --listening-stats --listening-stats-export-artists /tmp/artists.m3u`
- **THEN** 输出 `Exported 2 tracks to /tmp/artists.m3u`，文件按 Miles 的曲目在前、Bill 的曲目在后

#### Scenario: 预览与互斥

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/artists.m3u` 且不创建文件
- **WHEN** 用户同时传入 `--listening-stats-export` 与 `--listening-stats-export-artists`，或只传入 `--listening-stats-export-artists /tmp/a.m3u`
- **THEN** 以退出码 2 退出并在标准错误输出可读错误

### Requirement: 歌单批量导入命名模板

命令行 SHALL 允许 `--import-all-playlists <目录>` 配合可选的 `--import-name <模板>`：提供时每个导入歌单的名称 SHALL 取模板（其中 `{name}` 占位符替换为 M3U 文件基名；模板不含 `{name}` 时作为文件名前缀，即 `<模板><文件基名>`；展开后为空时回退文件基名），仍然遵守重名自动追加数字后缀与保留名 `favorites` 规避；`--dry-run` 的计数预览口径不变。`--import-name` 空白、或未与 `--import-playlist` / `--import-all-playlists` 同用时 SHALL 以退出码 2 退出；未提供模板时批量导入保持既有的文件基名命名。

#### Scenario: 命名模板占位符

- **WHEN** 目录中有 `Road.m3u` 与 `Late Night.m3u`，用户运行 `music-tui --import-all-playlists /tmp/backup --import-name "Backup: {name}"`
- **THEN** 创建歌单 `Backup: Road` 与 `Backup: Late Night`

#### Scenario: 无占位符作为前缀

- **WHEN** 用户运行 `music-tui --import-all-playlists /tmp/backup --import-name "B - "`
- **THEN** 创建歌单 `B - Road` 与 `B - Late Night`

#### Scenario: 模板重名与错误

- **WHEN** 模板展开后的名称已存在，例如再次运行 `--import-name "B - "` 且歌单 `B - Road` 已存在
- **THEN** 新歌单命名为 `B - Road (2)`，原有歌单保持不变
- **WHEN** 用户运行 `--import-all-playlists /tmp/backup --import-name "  "` 或只传入 `--import-name x` 而不带导入模式
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 收听统计小时分布

`--listening-stats` 与 `--listening-stats-json` SHALL 输出按 UTC 小时统计的播放分布：固定 24 项（`00`..`23`，字段 `hour`、`plays`、`duration_ms`）；无时间戳的播放不计入小时分布；`--query` 过滤与 `--listening-stats-days` 窗口生效时只统计匹配且窗口内的播放。文本模式 SHALL 在星期行之后只输出有播放的小时行 `Hour: <HH><TAB><次数><TAB><时长>`（00 在前）；JSON SHALL 增加 `hours` 数组，空日志为 24 项全 0。

#### Scenario: 文本小时分布

- **WHEN** 播放日志在 09:00（UTC）播放 1 次、10:00 与 11:00 各播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Hour: 09<TAB>1<TAB><时长>`、`Hour: 10<TAB>1<TAB><时长>` 与 `Hour: 11<TAB>1<TAB><时长>`，按小时升序且不出现 `Hour: 00`
- **AND** `Hour:` 行在 `Weekday:` 行之后、`Top:` 行之前

#### Scenario: JSON 小时分布与过滤

- **WHEN** 用户运行 `music-tui --listening-stats-json`
- **THEN** JSON 的 `hours` 含 24 项，首项 `hour` 为 `00`，`10` 项 `plays` 为 1
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"hours": [` 且 24 项播放次数均为 0

### Requirement: 按曲目移除播放日志命令行

命令行 SHALL 支持可重复旗标 `--remove-play-log <路径>`：打开本地数据库后按清理后路径把匹配曲库曲目的全部追加播放日志行删除，打印 `Removed N play-log entries` 并以 0 退出（N 为实际删除的日志行数；同一路径重复提供只计一次）；未匹配曲库或没有日志行的路径 SHALL 静默跳过；最近播放历史、累计播放统计、曲库、歌单与设置 SHALL NOT 被修改。`--dry-run` SHALL 打印 `Would remove N play-log entries` 且不写入。空白路径、缺少路径值或与其他一次性模式同用 SHALL 以退出码 2 退出；读写失败以 1 退出且不改动日志。帮助输出 SHALL 列出该选项。

#### Scenario: 移除指定曲目的日志行

- **WHEN** 播放日志含 a 的 2 行与 b 的 1 行，用户运行 `music-tui --remove-play-log /m/a.mp3 --remove-play-log /m/unknown.mp3`
- **THEN** 打印 `Removed 2 play-log entries` 且退出 0，播放日志只剩 b，播放历史与累计统计不变

#### Scenario: 干跑与重复路径

- **WHEN** 用户运行 `--remove-play-log /m/a.mp3 --remove-play-log /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 2 play-log entries` 且播放日志不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-play-log ""` 或同时传入 `--remove-play-log /m/a.mp3` 与 `--clear-play-log`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 重复曲目报告全部成员 M3U 导出

命令行 SHALL 支持修饰旗标 `--duplicate-report-m3u-all <路径>`，只能与 `--duplicate-report` 或 `--duplicate-report-json` 一起使用且 SHALL NOT 与 `--duplicate-report-m3u` 同时提供（否则以退出码 2 退出）：把当前报告的重复组（遵守 `--query` 与 `--limit`）的每个成员按显示顺序与组内原有顺序写出为 M3U 文件并打印 `Exported N tracks to <路径>`；支持 `--absolute`、`--csv` 与 `--dry-run`（只打印 `Would export N tracks to <路径>` 而不写文件）；无重复组时写出仅含 `#EXTM3U` 头的文件。

#### Scenario: 导出全部重复成员

- **WHEN** 报告的重复组含 2 组共 4 首曲目，用户运行 `music-tui --duplicate-report --duplicate-report-m3u-all /tmp/all.m3u`
- **THEN** 输出 `Exported 4 tracks to /tmp/all.m3u`，文件包含全部 4 首曲目

#### Scenario: 预览与互斥

- **WHEN** 用户额外传入 `--dry-run`
- **THEN** 输出 `Would export 4 tracks to /tmp/all.m3u` 且不创建文件
- **WHEN** 用户同时传入 `--duplicate-report-m3u` 与 `--duplicate-report-m3u-all`，或只传入 `--duplicate-report-m3u-all /tmp/all.m3u`
- **THEN** 以退出码 2 退出并在标准错误输出可读错误

### Requirement: 清除搜索历史命令行

命令行 SHALL 支持一次性模式 `--clear-search-history`：打开本地数据库后按共享的搜索历史解析规则统计 `search_history` 设置中的条目数，删除该设置键并打印 `Cleared N search history entries` 并退出 0；`--dry-run` SHALL 打印 `Would clear N search history entries` 且不修改数据库。其他设置、曲库、播放历史与统计 SHALL NOT 受影响；设置缺失或值非法时 N 为 0。该模式与其他一次性模式互斥（退出 2）；帮助输出 SHALL 列出该选项。

#### Scenario: 清除搜索历史

- **WHEN** 设置中含有 `search_history`（2 条查询），用户运行 `music-tui --clear-search-history`
- **THEN** 打印 `Cleared 2 search history entries` 并退出 0
- **AND** `search_history` 设置被删除，其他设置保留

#### Scenario: 试运行与参数错误

- **WHEN** 用户运行 `music-tui --clear-search-history --dry-run`
- **THEN** 打印 `Would clear 2 search history entries` 且设置保持不变
- **WHEN** 用户同时传入 `--clear-search-history` 与 `--stats`，或设置缺失时运行
- **THEN** 前者以 2 退出并输出可读错误，后者打印 `Cleared 0 search history entries` 并退出 0

### Requirement: 专辑列表命令行

命令行 SHALL 支持只读模式 `--list-albums` / `--list-albums-json`：按与 TUI 专辑视图相同的分组键（专辑艺术家回退艺术家后大小写不敏感，加专辑名大小写不敏感）聚合曲库。文本每组输出 `艺术家<TAB>专辑<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式`，摘要行 `<N> albums`；JSON 数组每项含 `artist`、`album`、`tracks`、`duration_ms`、`best_format`（空曲库为 `[]`）。默认顺序为曲库默认排序下各专辑首次出现的顺序；`--sort-by` 支持 `artist`、`album`、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出专辑

- **WHEN** 曲库含 Miles 的专辑 Kind（两首）与 Bill 的专辑 Portrait（一首），用户运行 `music-tui --list-albums`
- **THEN** 输出两行 `艺术家<TAB>专辑<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式` 与摘要 `2 albums` 并退出 0
- **WHEN** 用户运行 `music-tui --list-albums-json --sort-by tracks --limit 1`
- **THEN** 输出仅含 Kind 的单元素 JSON 数组且 `tracks` 为 2

### Requirement: 艺术家列表命令行

命令行 SHALL 支持只读模式 `--list-artists` / `--list-artists-json`：按曲目艺术家（回退专辑艺术家）聚合曲库。文本每组输出 `艺术家<TAB>专辑数<TAB>曲目数<TAB>总时长毫秒`，摘要行 `<N> artists`；JSON 数组每项含 `artist`、`albums`、`tracks`、`duration_ms`（空曲库为 `[]`）。默认按艺术家名（大小写不敏感）升序；`--sort-by` 支持 `name`、`albums`（降序）、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出艺术家

- **WHEN** 曲库含 Miles（专辑 Kind/Someday，两首）与 Bill（专辑 Portrait，一首），用户运行 `music-tui --list-artists`
- **THEN** 输出两行 `艺术家<TAB>专辑数<TAB>曲目数<TAB>总时长毫秒` 与摘要 `2 artists` 并退出 0
- **WHEN** 用户运行 `music-tui --list-artists-json --sort-by albums`
- **THEN** JSON 数组按 `albums` 降序排列，Miles 在首位

### Requirement: 分组列表查询排序截断与约束

专辑列表与艺术家列表四种模式均 SHALL 支持 `--query <查询>` 按分组字段（专辑：艺术家与专辑名；艺术家：艺术家名与成员专辑名）以共享子串分词规则过滤，支持 `--limit <N>` 截断（先过滤、排序再截断），`--sort-by` 候选分别限于各自支持的字段且 `--completion` 的 `--sort-by` 候选包含 `artist` 与 `albums`。未知 `--sort-by` 字段、负 `--limit`、空白 `--query` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；每种模式与其他模式互斥；帮助输出 SHALL 列出全部四个选项。

#### Scenario: 查询过滤

- **WHEN** 用户运行 `music-tui --list-artists --query miles`
- **THEN** 只输出 Miles 一行，摘要为 `1 artists`
- **WHEN** 用户运行 `music-tui --list-albums --query kind`
- **THEN** 只输出 Kind 一行，摘要为 `1 albums`

#### Scenario: 非法参数与互斥

- **WHEN** 用户运行 `--list-albums --sort-by name`、`--list-artists --limit -1`、`--list-artists --query " "`、`--list-albums --stats` 或 `--list-albums --list-artists`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 专辑与艺术家批量导出命令行

命令行 SHALL 支持 `--export-albums` 与 `--export-artists`（均可配合 `--export-dir <目录>`，默认 `<数据目录>/exports`）：分别按与 TUI 专辑视图相同的专辑分组键、以及曲目艺术家（回退专辑艺术家）分组，为每个分组写出一个扩展 M3U 文件。专辑文件名为 `<艺术家> - <专辑>.m3u`（空专辑名使用 `Unknown Album`），艺术家文件名为 `<艺术家>.m3u`，均经安全化文件名处理；已存在同名文件时 SHALL NOT 覆盖并追加 `-2`、`-3` 等后缀。完成后分别打印 `Exported N albums to <目录>` / `Exported N artists to <目录>` 并退出 0。

#### Scenario: 导出专辑分组

- **WHEN** 曲库含 Miles 的专辑 Kind（两首）与 Bill 的专辑 Portrait（一首），用户运行 `music-tui --export-albums --export-dir /tmp/out`
- **THEN** 生成 `Miles - Kind.m3u`（含两首曲目）与 `Bill - Portrait.m3u`，打印 `Exported 2 albums to /tmp/out` 并退出 0
- **WHEN** 再次运行同一命令
- **THEN** 新文件写为 `Miles - Kind-2.m3u` 等，原文件保持不变

#### Scenario: 导出艺术家分组与空曲库

- **WHEN** 用户运行 `music-tui --export-artists --export-dir /tmp/out`
- **THEN** 生成 `Miles.m3u`（含其全部 3 首曲目）与 `Bill.m3u`，打印 `Exported 2 artists to /tmp/out` 并退出 0
- **WHEN** 曲库为空时运行 `--export-albums --export-dir /tmp/out`
- **THEN** 不写出文件，打印 `Exported 0 albums to /tmp/out` 并退出 0

### Requirement: 分组批量导出修饰旗标

`--export-albums` 与 `--export-artists` SHALL 支持 `--query <查询>`（按分组字段以共享子串分词规则过滤，艺术家同时匹配成员专辑名）与 `--limit <N>`（先过滤、排序再截断），以及 `--absolute`（绝对路径 M3U）、`--csv`（写出共享表头 CSV，扩展名 `.csv`）与 `--dry-run`（校验后不创建文件或目录，打印 `Would export N albums to <目录>` / `Would export N artists to <目录>`）。`--export-dir` SHALL 可配合 `--export-all-playlists`、`--export-albums` 或 `--export-artists` 使用。`--sort-by` 候选分别为专辑 `artist`、`album`、`tracks`、`duration` 与艺术家 `name`、`albums`、`tracks`、`duration`，决定写出顺序。

#### Scenario: 过滤排序截断与试运行

- **WHEN** 用户运行 `music-tui --export-albums --export-dir /tmp/out --query kind --sort-by tracks --limit 1 --dry-run`
- **THEN** 打印 `Would export 1 albums to /tmp/out`，不创建任何文件
- **WHEN** 用户运行 `music-tui --export-artists --export-dir /tmp/out --csv`
- **THEN** 生成 `Miles.csv` 与 `Bill.csv`，首行为共享 CSV 表头

### Requirement: 分组批量导出参数约束

未知 `--sort-by` 字段、负 `--limit`、空白 `--query`、单独使用 `--export-dir` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；`--export-albums` 与 `--export-artists` 与其他模式互斥；帮助输出 SHALL 列出两个新选项。

#### Scenario: 参数错误与互斥

- **WHEN** 用户运行 `--export-albums --sort-by name`、`--export-artists --limit 0`、`--export-albums --list-albums`、`--export-dir /tmp/out`（未配合任何导出模式）或 `--export-artists --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 曲风分组列表命令行

命令行 SHALL 支持只读模式 `--list-genres` / `--list-genres-json`：按曲风标签（清理控制字符与首尾空白、大小写不敏感合并，空曲风曲目不计入）聚合曲库。文本每组输出 `曲风<TAB>艺术家数<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式`，摘要行 `<N> genres`；JSON 数组每项含 `genre`、`artists`、`tracks`、`duration_ms`、`best_format`（空曲库或无曲风标签时为 `[]`）。默认按曲风名（大小写不敏感）升序；`--sort-by` 支持 `name`、`artists`（降序）、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出曲风

- **WHEN** 曲库含 Jazz（Miles 两首、John 一首）与 rock（Bill 一首）曲风，另有曲风为空的曲目，用户运行 `music-tui --list-genres`
- **THEN** 输出 `Jazz<TAB>2<TAB>3<TAB>…<TAB>FLAC` 与 `rock<TAB>1<TAB>1<TAB>…<TAB>MP3` 两行及摘要 `2 genres`，空曲风曲目不出现
- **WHEN** 用户运行 `music-tui --list-genres-json --sort-by tracks --limit 1`
- **THEN** 输出单元素 JSON 数组且 `genre` 为 `Jazz`、`tracks` 为 3

### Requirement: 曲风分组批量导出命令行

命令行 SHALL 支持 `--export-genres [--export-dir <目录>]`（默认 `<数据目录>/exports`）：为每种曲风写出一个文件 `<曲风>.m3u`（`--csv` 时为 `<曲风>.csv` 并写出共享 CSV 表头），文件名为经安全化处理后的曲风名；已存在同名文件 SHALL NOT 覆盖并追加 `-2`、`-3` 等后缀。完成后打印 `Exported N genres to <目录>` 并退出 0；`--dry-run` SHALL 不创建文件或目录并打印 `Would export N genres to <目录>`。规则与修饰旗标同专辑/艺术家批量导出。

#### Scenario: 导出曲风分组

- **WHEN** 曲库含 Jazz（3 首曲目）与 rock（1 首），用户运行 `music-tui --export-genres --export-dir /tmp/out`
- **THEN** 生成 `Jazz.m3u`（含 3 首曲目）与 `rock.m3u`，打印 `Exported 2 genres to /tmp/out` 并退出 0
- **WHEN** 再次运行同一命令且目录已有同名文件
- **THEN** 写出 `Jazz-2.m3u` 等新文件，原文件保持不变
- **WHEN** 用户运行 `--export-genres --export-dir /tmp/out --csv --dry-run`
- **THEN** 打印 `Would export 2 genres to /tmp/out` 且不创建文件

### Requirement: 曲风分组查询排序与约束

`--list-genres`、`--list-genres-json` 与 `--export-genres` SHALL 支持 `--query <查询>`（按曲风名与成员艺术家名以共享子串分词规则过滤）与 `--limit <N>`（先过滤、排序再截断），导出模式另支持 `--absolute` 与 `--csv`；`--export-dir` SHALL 可配合 `--export-all-playlists`、`--export-albums`、`--export-artists` 或 `--export-genres`。未知 `--sort-by` 字段、负 `--limit`、空白 `--query`、单独使用 `--export-dir` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；三种模式与其他模式互斥；帮助输出 SHALL 列出 `--list-genres`、`--list-genres-json` 与 `--export-genres`。

#### Scenario: 查询与非法参数

- **WHEN** 用户运行 `music-tui --list-genres --query miles`
- **THEN** 只输出 Jazz 一行，摘要为 `1 genres`
- **WHEN** 用户运行 `--list-genres --sort-by artist`、`--export-genres --limit 0`、`--list-genres --query " "` 或 `--list-genres --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 批量导出跳过未变化文件

CLI 批量导出模式（`--export-all-playlists`、`--export-albums`、`--export-artists`、`--export-genres`）SHALL 在写入前检查基础文件名的目标文件：若该文件已存在且其内容与本次待写内容逐字节相同，SHALL 直接跳过写入并复用该文件，不创建新的数字后缀副本；内容不同或文件不存在时按既有规则写入（已存在且内容不同的同名文件不覆盖并追加 `-2`、`-3` 等后缀）。摘要行与 `--dry-run` 输出仍按导出分组数计数，内容不变。该规则 SHALL NOT 修改已有的 `--export-playlist` 等单文件导出覆盖行为。

#### Scenario: 重复导出不产生副本

- **WHEN** 用户运行 `music-tui --export-albums --export-dir /tmp/out` 后未改动曲库再次运行同一命令
- **THEN** 不生成 `-2` 后缀文件，原文件保持不变
- **WHEN** 曲库中某专辑新增一首曲目后再次运行
- **THEN** 该专辑写出带 `-2` 后缀的新文件，其他未变化专辑不再产生新副本

### Requirement: 收听统计常听专辑导出

命令行 SHALL 提供 `--listening-stats-export-albums <路径>`，仅可与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听专辑排行中各专辑的已播放曲目按专辑排行顺序（同一专辑内按播放次数降序、标题升序、ID 升序）写出为 M3U（`--csv` 为 CSV），遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`），成功打印 `Exported N tracks to <路径>`；单独使用、空路径、与 `--listening-stats-export` 或 `--listening-stats-export-artists` 同用 SHALL 以退出码 2 报错。专辑分组口径 SHALL 与 `--listening-stats` 的 `Top album` 行一致（清理后专辑名与艺术家组合，大小写不敏感）。

#### Scenario: 导出常听专辑曲目为 M3U

- **WHEN** 播放日志含 Miles/Kind 两张已播放曲目与 Bill/Portrait 一张，用户运行 `--listening-stats --listening-stats-export-albums /tmp/albums.m3u`
- **THEN** 文件按专辑排行顺序列出已播放曲目并打印 `Exported 3 tracks to /tmp/albums.m3u`

#### Scenario: 冲突模式拒绝

- **WHEN** 用户单独使用 `--listening-stats-export-albums`，或与 `--listening-stats-export-artists` 同用
- **THEN** 命令以退出码 2 失败并输出错误说明

### Requirement: 收听统计常听曲风导出

命令行 SHALL 提供 `--listening-stats-export-genres <路径>`，仅可与 `--listening-stats` 或 `--listening-stats-json` 同用：把常听曲风排行中各曲风的已播放曲目按曲风排行顺序（同一曲风内按播放次数降序、标题升序、ID 升序）写出为 M3U（`--csv` 为 CSV），遵守 `--query`、`--listening-stats-days`、`--absolute` 与 `--dry-run`（只打印 `Would export N tracks to <路径>`），成功打印 `Exported N tracks to <路径>`；单独使用、空路径、与任一其他 `--listening-stats-export*` 同用 SHALL 以退出码 2 报错。曲风分组口径 SHALL 与 `--listening-stats` 的 `Top genre` 行一致（清理后曲风名，大小写不敏感合并，空曲风排除）。

#### Scenario: 导出常听曲风曲目为 M3U

- **WHEN** 播放日志含 Jazz 两首已播放曲目与 Rock 一首，用户运行 `--listening-stats --listening-stats-export-genres /tmp/genres.m3u`
- **THEN** 文件按曲风排行顺序列出已播放曲目并打印 `Exported 3 tracks to /tmp/genres.m3u`

#### Scenario: 冲突模式拒绝

- **WHEN** 用户单独使用 `--listening-stats-export-genres`，或与 `--listening-stats-export-albums` 同用
- **THEN** 命令以退出码 2 失败并输出错误说明

### Requirement: 重复曲目报告排序选项

命令行 `--duplicate-report`、`--duplicate-report-json` 以及 `--duplicate-report-m3u` / `--duplicate-report-m3u-all` 导出 SHALL 接受 `--sort-by` 取值 `identity`（默认，按重复身份排序）、`count`（成员数降序，同数保持身份序）或 `quality`（最佳格式质量升序，同质量保持身份序），并在过滤 `--query` 之后、截断 `--limit` 之前排序；其他取值 SHALL 以退出码 2 报错。帮助输出与 README 命令行表 SHALL 列出该选项。

#### Scenario: 按成员数导出重复报告

- **WHEN** 曲库有两个重复组（成员数 2 与 3），用户运行 `--duplicate-report --sort-by count`
- **THEN** 首行输出成员数为 3 的组
- **WHEN** 用户运行 `--duplicate-report-m3u /tmp/d.m3u --sort-by quality`
- **THEN** 导出的最佳成员顺序按最佳格式质量升序排列

### Requirement: 缺失文件报告导出

命令行 SHALL 允许 `--export-out <路径>` 与 `--missing-files` 或 `--missing-files-json` 同用：把 `--query` 过滤、`--sort-by` 排序、`--limit` 截断后的缺失曲目按既有导出格式写出（默认 M3U；`--csv` 为共享 CSV 头部；`--absolute` 可配合 M3U），成功打印 `Exported N tracks to <路径>`，`--dry-run` 打印 `Would export N tracks to <路径>` 且不写文件；清单为空时写出仅含 `#EXTM3U` 头的文件（CSV 仅含表头）。`--export-out` 单独使用或不与受支持模式同用仍 SHALL 以退出码 2 报错。

#### Scenario: 导出缺失文件为 M3U

- **WHEN** 曲库有两首缺失曲目，用户运行 `--missing-files --export-out /tmp/missing.m3u`
- **THEN** 文件包含这两首曲目并打印 `Exported 2 tracks to /tmp/missing.m3u`

#### Scenario: CSV 与 dry-run

- **WHEN** 用户运行 `--missing-files-json --export-out /tmp/missing.csv --csv --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/missing.csv` 且不创建文件

### Requirement: 搜索历史列表

命令行 SHALL 提供只读模式 `--list-search-history` 与 `--list-search-history-json`：按 `store.DecodeSearchHistory` 规则解码 `search_history` 设置（去空白、去重、上限 50，非法值视为空），文本模式每条查询一行后打印 `<N> search history entries`，JSON 模式输出字符串数组（空时为 `[]`）；两者 SHALL 支持 `--query`（共享子串匹配）、`--limit` 与 `--sort-by text|length`（默认保持最新在前，未知字段退出 2）。这两个模式 SHALL 与其他一次性模式互斥（退出 2）、不修改数据库，并出现在帮助输出中。

#### Scenario: 列出搜索历史

- **WHEN** 设置 `search_history` 为 `["s:miles","a:kind"]`，用户运行 `--list-search-history`
- **THEN** 输出两行 `s:miles`、`a:kind` 与 `2 search history entries`

#### Scenario: 过滤排序与 JSON

- **WHEN** 用户运行 `--list-search-history-json --query kind`
- **THEN** 输出只含 `a:kind` 的 JSON 数组

### Requirement: 按查询删除搜索历史

命令行 SHALL 支持可重复的一次性模式 `--remove-search-history <查询>`：读取设置键 `search_history` 并按 `store.DecodeSearchHistory` 规则解码（非法值视为空），删除去除首尾空白后与任一参数精确相等的查询，其余条目保持原有顺序，写回编码后的历史（全部删除时等同于清除设置）；打印 `Removed <N> search history entries`，`--dry-run` 只打印 `Would remove <N> search history entries` 且不写库；未命中或空历史打印 0 并成功退出 0。空参数退出 2，与其他一次性模式互斥（退出 2），并出现在帮助输出中。

#### Scenario: 删除指定查询

- **WHEN** 设置 `search_history` 为 `["s:miles","a:kind","t:blue"]`，用户运行 `--remove-search-history " a:kind "`
- **THEN** 输出 `Removed 1 search history entries` 且设置写回为 `["s:miles","t:blue"]`

#### Scenario: 预览与未命中

- **WHEN** 用户运行 `--remove-search-history missing --dry-run`
- **THEN** 输出 `Would remove 0 search history entries` 且设置保持不变
- **WHEN** 用户运行 `--remove-search-history ""` 或与 `--stats` 组合
- **THEN** 退出 2 并在标准错误输出提示

### Requirement: 收藏歌单导出

命令行 SHALL 允许 `--list-favorites` 与 `--list-favorites-json` 搭配 `--export-out <路径>`：先按 `--query` 过滤、`--sort-by` 排序并 `--limit` 截断收藏歌单曲目，再写出文件——默认扩展 M3U（`--absolute` 写绝对路径），`--csv` 写 CSV（与 `--absolute` 互斥）；`--dry-run` SHALL 只打印 `Would export N tracks to <路径>` 且不写文件，成功时打印 `Exported N tracks to <路径>`；收藏为空时 M3U 只含 `#EXTM3U` 头、CSV 只含表头。`--export-out` 缺少路径或与其他模式组合时退出 2。

#### Scenario: 导出收藏为 M3U

- **WHEN** 收藏歌单含两首曲目，用户运行 `--list-favorites --export-out /tmp/fav.m3u`
- **THEN** 写出扩展 M3U 并输出 `Exported 2 tracks to /tmp/fav.m3u`

#### Scenario: CSV 与预览

- **WHEN** 用户运行 `--list-favorites --export-out /tmp/fav.csv --csv --dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/fav.csv` 且不创建文件
- **WHEN** 同时给出 `--csv` 与 `--absolute`
- **THEN** 退出 2 并提示不能组合

### Requirement: 倒序排序旗标

命令行 SHALL 提供修饰旗标 `--sort-desc`：与 `--sort-by` 同用时，把所有按 `--sort-by` 排序的只读列表、导出、队列/歌单排序与分组列表的最终顺序反转为相反方向（稳定排序的并列项次序同样反转）；单独使用 `--sort-desc` 而不带 `--sort-by` SHALL 退出 2；`--sort-desc` SHALL 出现在帮助与 README 生成文档中。

#### Scenario: 曲库列表倒序

- **WHEN** 用户运行 `--list-tracks --sort-by title --sort-desc`
- **THEN** 曲目按标题降序输出，末尾计数与正序一致

#### Scenario: 缺少排序字段

- **WHEN** 用户仅运行 `--list-tracks --sort-desc`
- **THEN** 命令退出 2 并在标准错误提示需要 `--sort-by`

### Requirement: CSV 曲目列表导入

`--import-playlist`、`--import-all-playlists`、`--import-queue` 与 `--import-queue-next` SHALL 同时接受 `.m3u` 与 `.csv` 曲目列表：`.csv` 文件按标准 CSV 解析（支持双引号字段与转义），首行若含 `path` 列（大小写不敏感）则取该列，否则取最后一列作为曲目路径；相对路径 SHALL 相对列表文件所在目录解析，绝对路径与 URL 原样保留；重复路径 SHALL 去重并保持首次出现顺序，无法解析的 CSV SHALL 报错并退出非 0。`--import-all-playlists <目录>` SHALL 同时扫描 `.m3u` 与 `.csv` 文件，并以去掉扩展名的文件基名应用 `--import-name` 模板。

#### Scenario: 导入 CSV 歌单

- **WHEN** `mix.csv` 首行为 `artist,title,path` 且包含两行曲目路径，用户运行 `--import-playlist mix.csv`
- **THEN** 创建名为 `mix` 的歌单并包含两首匹配曲目并输出 `Imported 2 tracks into mix`

#### Scenario: 批量目录混合格式

- **WHEN** 目录内同时有 `a.m3u` 与 `b.csv`，用户运行 `--import-all-playlists <目录>`
- **THEN** 两个文件都作为歌单导入，摘要计数包含两者

### Requirement: 歌词导出应用偏移

`--lyrics-export <路径>` 与 `--lyrics-export-json <路径>` SHALL 在输出前应用该曲目保存的 `lyrics_offset`（毫秒，缺失或非法视为 0，范围 ±30000）：文本模式的同步歌词时间戳与 JSON 的每行 `time_ms` SHALL 增加该偏移并把负值钳制为 0，JSON 对象 SHALL 增加 `offset_ms` 字段记录应用的偏移值；纯文本歌词不带时间戳，不受偏移影响；偏移为 0 时输出 SHALL 与未引入偏移前保持一致。

#### Scenario: 正偏移平移时间戳

- **WHEN** 曲目首行时间为 1000ms 且保存的歌词偏移为 +500ms，用户运行 `--lyrics-export`
- **THEN** 首行显示 `[00:01.50]` 且 JSON 的 `offset_ms` 为 500、首行 `time_ms` 为 1500

#### Scenario: 负偏移钳制到零

- **WHEN** 曲目首行时间为 100ms 且偏移为 -500ms
- **THEN** 首行时间戳为 `00:00.00`（JSON `time_ms` 为 0）

### Requirement: 按歌单从队列移除

命令行 SHALL 支持可重复的一次性模式 `--queue-remove-playlist <歌单名>`：打开持久化队列后移除该歌单全部曲目对应的队列条目（按曲库曲目 ID 匹配，歌单内重复曲目只计一次），打印 `Removed <N> tracks from the queue`；`--dry-run` SHALL 只打印 `Would remove <N> tracks from the queue` 且不写库；与 `--queue-remove <路径>` 同时给出时两类移除合并去重并输出一次摘要；未知歌单 SHALL 向标准错误输出可读错误并退出 1；名称为空或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 移除歌单对应队列条目

- **WHEN** 队列为 a、b、c，歌单 Road 含曲目 b 与 c，用户运行 `--queue-remove-playlist Road`
- **THEN** 输出 `Removed 2 tracks from the queue` 且队列只剩 a

#### Scenario: 组合与未知歌单

- **WHEN** 用户运行 `--queue-remove-playlist Missing`
- **THEN** 退出 1 并输出可读错误
- **WHEN** 用户运行 `--queue-remove-playlist Road --queue-remove a --dry-run`
- **THEN** 输出 `Would remove 3 tracks from the queue` 且队列不变

### Requirement: 相同内容导出跳过写入

利用 `--export-out` 或路径旗标写出 M3U / CSV 的单文件导出模式在目标文件已存在且内容与本次将要写出的字节完全相同时 SHALL 跳过写入并把标准输出摘要改为 `Unchanged <路径> (<N> tracks)`；内容不同或文件不存在时 SHALL 照常写入并打印 `Exported <N> tracks to <路径>`；`--dry-run` 仍只打印 `Would export <N> tracks to <路径>`。该判定 SHALL 覆盖 `--export-playlist`、`--playlist-tracks`、`--list-tracks`、`--search`、`--history`、`--top-played`、`--missing-files`、`--export-queue` 与 `--list-favorites` 的 `--export-out` 导出。

#### Scenario: 重复导出同内容

- **WHEN** 用户两次运行 `--export-playlist Road --export-out /tmp/road.m3u` 且期间无变化
- **THEN** 第二次输出 `Unchanged /tmp/road.m3u (2 tracks)` 且文件修改时间不变

#### Scenario: 内容变化后重新写入

- **WHEN** 曲库变化后再次导出到同一路径
- **THEN** 输出 `Exported 3 tracks to /tmp/road.m3u` 并覆盖文件

### Requirement: 按查询从队列移除

命令行 SHALL 支持可重复的一次性模式 `--queue-remove-search <查询>`：按与 `--search-queue` 及 TUI 相同的共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目，并移除持久化队列中命中曲目的全部条目（多条查询取并集，队列中已不在曲库的条目不受影响），打印 `Removed <N> tracks from the queue`；`--dry-run` SHALL 只打印 `Would remove <N> tracks from the queue` 且不写库；SHALL 可与 `--queue-remove <路径>` 及 `--queue-remove-playlist <歌单名>` 任意组合为同一次移除（去重并输出一次摘要）；查询为空或仅空白、或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询移除队列条目

- **WHEN** 队列含 Alpha、Beta、Alpha (Live)，用户运行 `--queue-remove-search live`
- **THEN** 输出 `Removed 1 tracks from the queue` 且队列只剩 Alpha、Beta

#### Scenario: 查询组合字段前缀与排除词项

- **WHEN** 用户运行 `--queue-remove-search "miles -live"` 或 `--queue-remove-search "-f:mp3"`
- **THEN** 仅队列中命中该共享搜索语义的曲目条目被移除

#### Scenario: 与其他移除模式合并与预演

- **WHEN** 用户运行 `--queue-remove-search jazz --queue-remove <Alpha 路径> --dry-run`
- **THEN** 输出合并去重后的 `Would remove <N> tracks from the queue` 且队列不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--queue-remove-search "   "` 或与 `--stats` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 批量导出歌词命令行

命令行 SHALL 支持一次性模式 `--export-all-lyrics`：按曲库顺序遍历（可配合 `--query` 与 `--limit`），把有本地歌词的曲目写出到 `--export-dir`（缺省为数据目录下的 `lyrics-export`），无本地歌词的曲目跳过并计数。标准输出打印 `Exported <N> lyrics files to <目录> (skipped <M> tracks without lyrics)`；`--dry-run` SHALL 只打印对应的 `Would export ...` 摘要且不创建目录或写文件；与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 导出同步与纯文本歌词

- **WHEN** 曲库包含一首带相邻 `.lrc` 和一首带纯文本歌词的曲目，用户运行 `--export-all-lyrics --export-dir /tmp/lyr`
- **THEN** `/tmp/lyr` 下生成对应的 `.lrc` 与 `.txt` 文件
- **AND** 输出 `Exported 2 lyrics files to /tmp/lyr (skipped 0 tracks without lyrics)`

#### Scenario: 跳过无歌词曲目与重复导出

- **WHEN** 曲库另有一首没有本地歌词的曲目，用户再次运行同一导出
- **THEN** 输出 `Exported 2 lyrics files to /tmp/lyr (skipped 1 tracks without lyrics)`
- **AND** 已存在且内容相同的文件不被重写（修改时间不变）

#### Scenario: 预览与过滤

- **WHEN** 用户运行 `--export-all-lyrics --export-dir /tmp/lyr --query title --limit 1 --dry-run`
- **THEN** 只统计过滤后的曲目并打印 `Would export <N> lyrics files to /tmp/lyr (...)` 且不创建目录

### Requirement: 批量歌词文件命名与格式

批量导出的歌词文件名 SHALL 取 `<艺术家> - <标题>`（无艺术家时仅标题）经 `SanitizeFilename` 处理；同步歌词 SHALL 写为 `.lrc`，每行 `[MM:SS.CC] 文本` 并应用该曲目已保存的歌词偏移（夹紧到不小于 0）；纯文本歌词 SHALL 写为 `.txt`，按原文逐行输出且不应用偏移。同名不同内容 SHALL 依次追加 `-2`、`-3` 后缀；目标文件已存在且内容完全相同时 SHALL 跳过写入。

#### Scenario: 同步歌词应用偏移

- **WHEN** 同步歌词曲目保存了 +500ms 歌词偏移且首行时间为 100ms
- **THEN** 导出的 `.lrc` 中该行时间戳为加偏移后的 `[00:00.60]`
- **AND** 负偏移使时间戳小于零时夹紧为 `[00:00.00]`

#### Scenario: 同名冲突与纯文本

- **WHEN** 两首不同曲目得到相同导出文件名且内容不同
- **THEN** 第二个文件追加 `-2` 后缀写出
- **AND** 纯文本歌词写出为 `.txt` 且内容不含时间戳

### Requirement: 队列指定位置插入命令行

命令行 SHALL 支持可重复的一次性模式 `--queue-insert <路径>…` 与 `--to-index <n>` 同用：把曲库中对应曲目按参数顺序插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），跳过已在队列中的曲目，保留队列里已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` SHALL 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；路径为空、不是受支持音频或不在曲库中时退出 1 并输出可读错误；`--queue-insert` 未给出 `--to-index`、`--to-index` 为负、与 `--queue-move` 组合或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 插入到队列中间

- **WHEN** 队列为 A、B、C，用户运行 `--queue-insert /m/d.mp3 --to-index 1`
- **THEN** 队列变为 A、D、B、C 且输出 `Inserted 1 tracks into the queue at position 2`

#### Scenario: 越界与已入队曲目

- **WHEN** 队列为 A、B，用户运行 `--queue-insert /m/a.mp3 /m/c.mp3 --to-index 99`
- **THEN** A 被跳过，队列变为 A、B、C 且输出 `Inserted 1 tracks into the queue at position 3`

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--queue-insert /m/d.mp3 --to-index 0 --dry-run`
- **THEN** 输出 `Would insert 1 tracks into the queue at position 1` 且队列不变
- **WHEN** 用户运行 `--queue-insert /m/d.mp3`（缺少 `--to-index`）或 `--queue-insert /m/d.mp3 --to-index 0 --queue-move /m/a.mp3 --to-index 0`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按查询批量收藏与取消收藏命令行

命令行 SHALL 支持可重复的一次性模式 `--favorite-search <查询>` 与 `--unfavorite-search <查询>`：按与 `--search` / `--search-queue` 相同的共享搜索语义（字段前缀、引号短语、`-` 排除词项）匹配曲库曲目，多条查询取并集去重，分别把匹配曲目加入或移出内置收藏歌单（加入时跳过已收藏，移出时只移除已收藏），并打印 `Favorited <N> tracks` / `Unfavorited <N> tracks`；`--dry-run` SHALL 只打印 `Would favorite <N> tracks` / `Would unfavorite <N> tracks` 且不写库。查询为空或仅空白、两个旗标同时给出、与 `--favorite` / `--unfavorite` 同时给出或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 按查询批量收藏

- **WHEN** 曲库含爵士与流行曲目，用户运行 `--favorite-search g:jazz -live`
- **THEN** 流派含 jazz 且标题/专辑不含 live 的曲目全部加入收藏歌单
- **AND** 输出 `Favorited <N> tracks`

#### Scenario: 按查询批量取消收藏与预演

- **WHEN** 用户运行 `--unfavorite-search s:miles --dry-run`
- **THEN** 输出 `Would unfavorite <N> tracks` 且收藏歌单不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--favorite-search "  "` 或 `--favorite-search jazz --unfavorite-search rock` 或 `--favorite-search jazz --favorite /m/a.mp3`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 歌单指定位置插入查询匹配曲目命令行

命令行 SHALL 支持一次性模式 `--playlist-insert-search <歌单名>` 配合 `--query <查询>` 与 `--to-position <下标>`：按共享搜索语义匹配曲库曲目（可配合 `--sort-by` 排序与 `--limit` 截断），把结果按顺序插入歌单从 0 起始的 `下标` 位置（越界夹紧到末尾），跳过已在歌单中的曲目，打印 `Inserted <N> tracks into <歌单名> at position <下标+1>`；`--dry-run` 只打印 `Would insert ...` 预览且不改动歌单；未知歌单退出 1；缺少歌单名、`--query`、`--to-position`、下标为负或与其它歌单增删模式及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询插入到歌单位置

- **WHEN** 歌单 Road 含 A、B，曲库中 C、D 匹配查询 `g:jazz`，用户运行 `--playlist-insert-search Road --query g:jazz --to-position 1`
- **THEN** 歌单变为 A、C、D、B 且输出 `Inserted 2 tracks into Road at position 2`

#### Scenario: 排序截断与跳过已存在

- **WHEN** 匹配集合含已在歌单中的 A 与 C、D，用户运行 `--playlist-insert-search Road --query g:jazz --sort-by title --limit 2 --to-position 0`
- **THEN** 仅按排序截断后的前 2 首参与插入，已在歌单中的 A 被跳过
- **AND** 其余曲目按顺序插到位置 1

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--playlist-insert-search Road --query jazz --to-position 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into Road at position 1` 且歌单不变
- **WHEN** 用户运行 `--playlist-insert-search Road --query jazz`（缺少 `--to-position`）或与 `--playlist-add-search Road` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 队列指定位置插入查询匹配曲目命令行

命令行 SHALL 支持可重复的一次性模式 `--queue-insert-search <查询>` 与 `--to-index <n>` 同用：按共享搜索语义匹配曲库曲目（可配合 `--sort-by` 排序与 `--limit` 截断），把匹配曲目按顺序插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），跳过已在队列中的曲目，保留队列里已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；缺少 `--to-index`、查询为空、下标为负、与 `--queue-move` 或 `--queue-insert` 组合，或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询插入到队列位置

- **WHEN** 队列为 A、B、C，曲库中 C、D 匹配查询 `g:Jazz`，用户运行 `--queue-insert-search g:Jazz --to-index 1`
- **THEN** 队列变为 A、D、B、C 且输出 `Inserted 1 tracks into the queue at position 2`

#### Scenario: 排序截断与预演

- **WHEN** 用户运行 `--queue-insert-search g:Jazz --sort-by title --limit 1 --to-index 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into the queue at position 1` 且队列不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--queue-insert-search g:Jazz`（缺少 `--to-index`）或 `--queue-insert-search g:Jazz --to-index 0 --queue-move /m/a.mp3 --to-index 0`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 歌单曲目插入队列指定位置命令行

命令行 SHALL 支持一次性模式 `--queue-playlist-insert <歌单名>` 与 `--to-index <n>` 同用：按歌单顺序取曲目（可配合 `--query` 过滤、`--sort-by` 排序与 `--limit` 截断），跳过已在队列中的曲目，把其余曲目插入持久化队列从 0 起始的 `n` 位置（越界夹紧到 `[0, 队列长度]`），保留已失效条目与其他条目顺序，打印 `Inserted <N> tracks into the queue at position <n+1>`；`--dry-run` 只打印 `Would insert <N> tracks into the queue at position <n+1>` 且不写库；未知歌单退出 1；缺少歌单名或 `--to-index`、下标为负或与其他队列写模式及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 歌单曲目插入到队列位置

- **WHEN** 歌单 Road 含 C、D，队列为 A、B，用户运行 `--queue-playlist-insert Road --to-index 1`
- **THEN** 队列变为 A、C、D、B 且输出 `Inserted 2 tracks into the queue at position 2`

#### Scenario: 查询过滤、排序截断与跳过已存在

- **WHEN** 歌单含 A、C、D，队列已含 A，用户运行 `--queue-playlist-insert Road --query c --limit 1 --to-index 0`
- **THEN** 仅按过滤截断后的曲目参与插入，跳过已在队列中的曲目，其余按顺序插到位置 1

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--queue-playlist-insert Road --to-index 0 --dry-run`
- **THEN** 输出 `Would insert <N> tracks into the queue at position 1` 且队列不变
- **WHEN** 用户运行 `--queue-playlist-insert Road`（缺少 `--to-index`）或与 `--queue-playlist Road` 组合
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按查询移除播放历史与统计

命令行 SHALL 支持可重复的 `--remove-history-search <查询>`、`--remove-stats-search <查询>` 与 `--remove-play-log-search <查询>`：按共享搜索语义匹配曲库曲目，分别从最近播放历史、累计播放统计与追加播放日志移除匹配曲目的记录，可与对应的路径模式（`--remove-history` / `--remove-stats` / `--remove-play-log`）同用并合并匹配集合；`--dry-run` SHALL 只打印既有 `Would remove N ...` 预览且不写库；空查询、与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这三个选项。

#### Scenario: 按查询移除播放历史

- **WHEN** 播放历史含 A、B、C，用户运行 `--remove-history-search g:Jazz`
- **THEN** 仅爵士曲风匹配曲目的历史记录被移除并打印 `Removed N history entries`

#### Scenario: 按查询移除统计与播放日志

- **WHEN** 用户运行 `--remove-stats-search t:Echo --dry-run` 与 `--remove-play-log-search t:Echo`
- **THEN** 分别输出 `Would remove N play stats` 预览与移除该曲目全部播放日志记录并打印 `Removed N play-log entries`

#### Scenario: 空查询与冲突

- **WHEN** 用户运行 `--remove-history-search ""` 或 `--remove-stats-search x --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按查询过滤后合并歌单命令行

命令行 SHALL 允许 `--merge-playlist <源> --into-playlist <目标>` 与 `--query <查询>`、`--sort-by <字段>`、`--limit <N>` 同用：先对源歌单曲目按共享搜索语义过滤、按字段排序并截断，再把结果合并到目标歌单（跳过目标已有曲目）；目标歌单不存在时用过滤后的子集新建；`--dry-run` 仅打印 `Would merge <N> tracks into <目标>` 预览且不写库；未知源歌单退出 1；缺少 `--into-playlist`、源与目标同名或与其他一次性模式组合时退出 2；帮助输出 SHALL 保留该选项。

#### Scenario: 过滤后合并到已有歌单

- **WHEN** 源歌单含 A、B、C，目标歌单含 A，用户运行 `--merge-playlist 源 --into-playlist 目标 --query g:Jazz`
- **THEN** 仅匹配爵士的源歌单曲目参与合并，已在目标中的曲目被跳过，并打印 `Merged N tracks into 目标`

#### Scenario: 排序截断与预演

- **WHEN** 用户运行 `--merge-playlist 源 --into-playlist 目标 --sort-by title --limit 1 --dry-run`
- **THEN** 只预览排序截断后一首曲目的合并，输出 `Would merge <N> tracks into 目标` 且目标歌单不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--merge-playlist 源 --query x`（缺少 `--into-playlist`）或 `--merge-playlist 源 --into-playlist 目标 --query x --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 队列缺失条目移至末尾命令行

命令行 SHALL 支持一次性模式 `--queue-missing-last`：把持久化队列重排为仍在曲库中的条目在前、已失效（不在曲库）条目在后，两组各保持原有相对顺序；打印 `Moved <N> missing entries to the end of the queue`（无缺失条目时为 0 且不改动设置）；`--dry-run` 只打印 `Would move <N> missing entries to the end of the queue` 预览且不写库；与其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 缺失条目移到末尾

- **WHEN** 队列为 A、Missing1、B、Missing2、C，用户运行 `--queue-missing-last`
- **THEN** 队列变为 A、B、C、Missing1、Missing2 且输出 `Moved 2 missing entries to the end of the queue`

#### Scenario: 预演与无缺失条目

- **WHEN** 用户运行 `--queue-missing-last --dry-run`
- **THEN** 输出 `Would move 2 missing entries to the end of the queue` 且队列不变
- **WHEN** 队列全部仍在曲库中，用户运行 `--queue-missing-last`
- **THEN** 输出 `Moved 0 missing entries to the end of the queue` 且顺序不变

#### Scenario: 非法组合

- **WHEN** 用户运行 `--queue-missing-last --queue-reverse`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 清空与截断歌单命令行

命令行 SHALL 支持一次性模式 `--clear-playlist <歌单名>` 与 `--trim-playlist <歌单名> --to-position <下标>`：`--clear-playlist` 清空指定歌单全部曲目并打印 `Cleared <N> tracks from <歌单名>`；`--trim-playlist` 移除歌单从 0 起始下标 `下标` 及之后的全部曲目（下标小于 0 视为清空，超过歌单长度时移除 0 首）并打印 `Removed <N> tracks from <歌单名>`；两者 `--dry-run` 分别只打印 `Would clear <N> tracks from <歌单名>` 与 `Would remove <N> tracks from <歌单名>` 且不写库；未知歌单退出 1；歌单名为空、`--trim-playlist` 缺少 `--to-position`、下标为负或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 清空歌单与预演

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `--clear-playlist Road`
- **THEN** 歌单变为空且输出 `Cleared 3 tracks from Road`
- **WHEN** 用户运行 `--clear-playlist Road --dry-run`
- **THEN** 输出 `Would clear 3 tracks from Road` 且歌单不变

#### Scenario: 截断歌单尾部

- **WHEN** 歌单 Road 含 A、B、C、D，用户运行 `--trim-playlist Road --to-position 2`
- **THEN** 仅保留 A、B 且输出 `Removed 2 tracks from Road`

#### Scenario: 非法输入

- **WHEN** 用户运行 `--trim-playlist Road`（缺少 `--to-position`）、`--trim-playlist Road --to-position -1` 或 `--clear-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 移除歌单缺失曲目命令行

命令行 SHALL 支持一次性模式 `--remove-missing-from-playlist <歌单名>` 与 `--remove-missing-from-all-playlists`：删除歌单中曲目 ID 已不在曲库的孤立行；单个歌单打印 `Removed <N> missing tracks from <歌单名>`，全部模式打印每个有缺失的歌单一行并输出汇总 `Removed <N> missing tracks from <M> playlists`；`--dry-run` 分别只打印 `Would remove <N> missing tracks from <歌单名>` 与 `Would remove <N> missing tracks from <M> playlists` 预览且不写库；未知歌单退出 1；歌单名为空、与其它一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 移除单个歌单缺失曲目

- **WHEN** 歌单 Road 含 2 首仍在曲库的曲目与 1 首已删除曲目的孤立行，用户运行 `--remove-missing-from-playlist Road`
- **THEN** 孤立行被删除且输出 `Removed 1 missing tracks from Road`

#### Scenario: 全部歌单清理与预演

- **WHEN** Road 与 Mix 各含 1 条缺失行，用户运行 `--remove-missing-from-all-playlists --dry-run`
- **THEN** 输出 `Would remove 2 missing tracks from 2 playlists` 且不写库

#### Scenario: 非法输入

- **WHEN** 用户运行 `--remove-missing-from-playlist ""` 或 `--remove-missing-from-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 在线歌词缓存信息命令行

命令行 SHALL 支持只读一次性模式 `--lyrics-cache-info`：统计在线歌词缓存目录中的缓存条目数与普通文件总大小，并打印 `Lyrics cache: <N> files, <大小>`（大小使用与 `--cover-cache-info` 相同的人类可读格式，空缓存为 `0 B`）；缓存目录不存在时视为空缓存并退出 0；与 `--dry-run` 或其它一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 打印缓存条目数与大小

- **WHEN** 在线歌词缓存目录含 2 个缓存文件共 2 字节，用户运行 `--lyrics-cache-info`
- **THEN** 输出 `Lyrics cache: 2 files, 2 B` 并退出 0

#### Scenario: 空缓存与非法组合

- **WHEN** 缓存目录为空，用户运行 `--lyrics-cache-info`
- **THEN** 输出 `Lyrics cache: 0 files, 0 B`
- **WHEN** 用户运行 `--lyrics-cache-info --dry-run` 或 `--lyrics-cache-info --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按查询设置歌词偏移命令行

命令行 SHALL 支持一次性模式 `--lyrics-offset-search <查询>` 配合 `--offset-ms <毫秒>`：按共享搜索语义匹配曲库曲目并把偏移（夹紧到 ±30000 毫秒）保存到每个匹配曲目，打印 `Set lyrics offset for <N> tracks to <±秒>`；`--dry-run` 只打印 `Would set lyrics offset for <N> tracks to <±秒>` 且不写库；缺少 `--offset-ms`、查询为空或与 `--lyrics-offset` 及其他一次性模式组合时退出 2；帮助输出 SHALL 列出该选项。

#### Scenario: 按查询批量设置偏移

- **WHEN** 曲库中 2 首爵士曲目匹配查询 `g:Jazz`，用户运行 `--lyrics-offset-search g:Jazz --offset-ms 500`
- **THEN** 这 2 首曲目的歌词偏移保存为 500 且输出 `Set lyrics offset for 2 tracks to +0.5s`

#### Scenario: 预演与非法输入

- **WHEN** 用户运行 `--lyrics-offset-search g:Jazz --offset-ms -250 --dry-run`
- **THEN** 输出 `Would set lyrics offset for <N> tracks to -0.3s`（按毫秒四舍五入格式）且不写库
- **WHEN** 用户运行 `--lyrics-offset-search g:Jazz`（缺少 `--offset-ms`）或 `--lyrics-offset-search g:Jazz --offset-ms 0 --lyrics-offset /m/a.mp3`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按歌单批量收藏与取消收藏命令行

命令行 SHALL 支持一次性模式 `--favorite-playlist <歌单名>` 与 `--unfavorite-playlist <歌单名>`：把指定歌单的全部曲目加入 / 移出内置收藏歌单（仅统计成员关系发生变化的曲目），分别打印 `Favorited <N> tracks` / `Unfavorited <N> tracks`；`--dry-run` 只打印 `Would favorite <N> tracks` / `Would unfavorite <N> tracks` 且不写库；未知歌单退出 1；歌单名为空、同时给出两者或与 `--favorite` / `--unfavorite` / `--favorite-search` / `--unfavorite-search` 及其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 按歌单加入收藏

- **WHEN** 歌单 Road 含 A、B，收藏中已有 A，用户运行 `--favorite-playlist Road`
- **THEN** 仅 B 被加入收藏且输出 `Favorited 1 tracks`

#### Scenario: 按歌单移出收藏与预演

- **WHEN** 用户运行 `--unfavorite-playlist Road --dry-run`
- **THEN** 输出 `Would unfavorite <N> tracks` 且收藏不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--favorite-playlist ""`、`--favorite-playlist Road --unfavorite-playlist Road` 或 `--favorite-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误

### Requirement: 按歌单设置歌词偏移命令行

命令行 SHALL 支持 `--lyrics-offset-playlist <名称>` 配合 `--offset-ms <毫秒>`：为指定歌单（收藏歌单不区分大小写）全部曲库曲目写入夹紧到 ±30000 的歌词偏移，打印 `Set lyrics offset for N tracks to <带符号秒数>s`，`--dry-run` 打印 `Would set ...` 且不写入。缺少 `--offset-ms`、与 `--lyrics-offset` 或 `--lyrics-offset-search` 混用、名称为空或与其他一次性模式混用时退出 2。

#### Scenario: 按歌单设置偏移

- **WHEN** 歌单 Road 含 2 首曲目且用户运行 `--lyrics-offset-playlist Road --offset-ms 500`
- **THEN** 两首曲目都保存 `500` 并输出 `Set lyrics offset for 2 tracks to +0.5s`

#### Scenario: 按歌单参数校验

- **WHEN** 用户只传 `--lyrics-offset-playlist Road` 未配对 `--offset-ms`，或同时传入 `--lyrics-offset` 与 `--lyrics-offset-playlist`
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 批量移除歌词偏移命令行

命令行 SHALL 支持可重复的 `--remove-lyrics-offset-search <查询>` 与 `--remove-lyrics-offset-playlist <名称>`（可组合，结果取并集）。对匹配曲库曲目中已存在 `lyrics_offset.<id>` 设置者删除该设置且不改动其他偏移，打印 `Removed N lyrics offsets`，`--dry-run` 打印 `Would remove N lyrics offsets`。查询或名称为空、与其他一次性模式混用时退出 2。

#### Scenario: 按查询移除偏移

- **WHEN** 曲库中 2 首 Jazz 曲目已保存歌词偏移、另 1 首 Rock 曲目也保存了偏移，用户运行 `--remove-lyrics-offset-search g:Jazz`
- **THEN** 仅两首 Jazz 曲目的偏移被删除并输出 `Removed 2 lyrics offsets`
- **AND** Rock 曲目的偏移保持不变

#### Scenario: 并集去重

- **WHEN** 用户同时给出 `--remove-lyrics-offset-playlist Road` 与 `--remove-lyrics-offset-search t:Alpha`，其中 Alpha 属于 Road 且已保存偏移
- **THEN** 只删除 1 条偏移并输出 `Removed 1 lyrics offsets`

#### Scenario: 空查询校验

- **WHEN** 用户传入 `--remove-lyrics-offset-search` 且查询为空
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 按分组字段切换收藏命令行

命令行 SHALL 支持可重复的 `--favorite-group <字段>=<值>`，字段为 `artist`、`album`、`genre`、`album_artist`（不区分大小写），匹配 `artist` 时曲目艺术家为空回退专辑艺术家，`album`、`genre` 与 `artist` 比较不区分大小写，多条选择器取并集并去重。若并集内任一曲目已在收藏歌单中，则移除其中全部已收藏曲目并打印 `Unfavorited N tracks`；否则把全部曲目加入收藏并打印 `Favorited N tracks`；`--dry-run` 打印 `Would favorite N tracks` 或 `Would unfavorite N tracks` 且不写入。字段或值为空、字段未知、缺少选择器或与其他一次性模式混用时退出 2。

#### Scenario: 全部未收藏时加入

- **WHEN** 曲库中 2 首 Jazz 曲目均未收藏，用户运行 `--favorite-group genre=Jazz`
- **THEN** 两首曲目加入收藏并输出 `Favorited 2 tracks`

#### Scenario: 任一已收藏时整体移除

- **WHEN** 其中 1 首 Jazz 曲目已在收藏歌单中，用户运行 `--favorite-group genre=Jazz`
- **THEN** 仅移除那 1 首已收藏曲目并输出 `Unfavorited 1 tracks`

#### Scenario: 多选择器并集去重

- **WHEN** 用户传入 `--favorite-group artist=Alpha --favorite-group genre=Jazz` 且 Alpha 属于 Jazz
- **THEN** 选择器并集去重后统计曲目数不重复计数

#### Scenario: 参数校验

- **WHEN** 用户传入 `--favorite-group` 无值、`--favorite-group mood=happy` 或 `--favorite-group genre=`
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 歌单列表 JSON 缺失数字段

`--list-playlists-json` 输出的每个歌单对象 SHALL 包含整数字段 `missing`，值为该歌单 `playlist_tracks` 中已不在曲库的孤立行数量；没有缺失行时为 `0`。文本模式 `--list-playlists` 输出格式保持不变。

#### Scenario: JSON 报告缺失行

- **WHEN** 歌单 Road 含 1 条缺失行且用户运行 `--list-playlists-json`
- **THEN** Road 对应对象的 `missing` 字段为 `1`
- **AND** 无缺失行的歌单 `missing` 为 `0`

### Requirement: 批量排序与反转歌单列表命令行

命令行 SHALL 支持 `--sort-playlists --sort-by <字段>`：对全部非收藏歌单按 `name`（不区分大小写升序）、`tracks`（曲目数降序）、`duration`（总时长降序）或 `added`（创建时间升序，未知时间排后）排序并持久化顺序（收藏歌单固定首位），`--sort-desc` 反转排序结果，打印 `Sorted N playlists`（`--dry-run` 打印 `Would sort N playlists` 且不写入）。命令行 SHALL 支持 `--reverse-playlists` 反转非收藏歌单顺序并持久化，打印 `Reversed N playlists`（`--dry-run` 打印 `Would reverse N playlists`）。两模式与其他一次性模式互斥；`--sort-playlists` 缺少 `--sort-by` 或字段未知时退出 2。

#### Scenario: 按名称排序并持久化

- **WHEN** 歌单顺序为 Favorites、Zeta、Alpha 且用户运行 `--sort-playlists --sort-by name`
- **THEN** 非收藏歌单顺序变为 Alpha、Zeta 并输出 `Sorted 2 playlists`

#### Scenario: 反转歌单顺序

- **WHEN** 非收藏歌单顺序为 Alpha、Zeta 且用户运行 `--reverse-playlists`
- **THEN** 顺序变为 Zeta、Alpha 并输出 `Reversed 2 playlists`

#### Scenario: 排序字段校验

- **WHEN** 用户只传 `--sort-playlists` 未搭配 `--sort-by`，或 `--sort-by` 字段未知，或与 `--reverse-playlists` 混用
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 按歌单移除历史统计与播放日志命令行

命令行 SHALL 支持可重复的 `--remove-history-playlist <名称>`、`--remove-stats-playlist <名称>` 与 `--remove-play-log-playlist <名称>`（收藏歌单不区分大小写），与既有路径 / 查询选择器合并取并集去重：分别移除该歌单曲目在最近播放历史、累计播放统计与追加播放日志中的记录，保留其他曲目数据，输出既有摘要（`Removed N history entries` / `Removed N play stats` / `Removed N play-log entries`，`--dry-run` 输出 `Would ...` 预览且不写入）。未知歌单输出错误并以 1 退出；歌单名为空或与其他一次性模式混用时退出 2。

#### Scenario: 按歌单移除播放统计

- **WHEN** 歌单 Road 含 2 首有播放次数的曲目，另 1 首无关曲目也有统计，用户运行 `--remove-stats-playlist Road`
- **THEN** 仅 Road 的 2 首曲目统计被移除并输出 `Removed 2 play stats`
- **AND** 无关曲目统计保持不变

#### Scenario: 与查询选择器合并去重

- **WHEN** 用户同时给出 `--remove-history-playlist Road` 与 `--remove-history-search t:Alpha`，其中 Alpha 属于 Road
- **THEN** Alpha 只计数一次

#### Scenario: 未知歌单与空名称

- **WHEN** 用户运行 `--remove-play-log-playlist Missing` 或 `--remove-play-log-playlist "  "`
- **THEN** 未知歌单以 1 退出，空名称以 2 退出

### Requirement: 歌单头部插入命令行

命令行 SHALL 支持 `--playlist-prepend <名称> --track <路径>…`：把对应曲库曲目按参数顺序插入歌单头部（位置 0，跳过已在歌单中的曲目），打印 `Prepended N tracks to <名称>`，`--dry-run` 打印 `Would prepend N tracks to <名称>` 且不写入。命令行 SHALL 支持 `--prepend-playlist <源> --into-playlist <目标>`：把源歌单曲目（可配合 `--query` / `--sort-by` / `--limit`）按顺序插入目标歌单头部，跳过已在目标中的曲目，目标歌单不存在时创建（重名追加数字后缀），打印 `Prepended N tracks into <目标>` 或 `Would prepend N tracks into <目标>`。两模式与其他一次性模式互斥；缺少名称、路径或目的地时退出 2。

#### Scenario: 头部插入曲目

- **WHEN** 歌单 Road 为 [Beta] 且用户运行 `--playlist-prepend Road --track /m/a.mp3`
- **THEN** Road 顺序变为 [Alpha, Beta] 并输出 `Prepended 1 tracks to Road`

#### Scenario: 歌单头部合并去重

- **WHEN** 源歌单含 [Alpha, Beta]、目标歌单含 [Beta, Gamma] 且用户运行 `--prepend-playlist Source --into-playlist Target`
- **THEN** Target 顺序变为 [Alpha, Beta, Gamma] 并输出 `Prepended 1 tracks into Target`

#### Scenario: 参数校验

- **WHEN** 用户只传 `--playlist-prepend Road` 缺少 `--track`，或只传 `--prepend-playlist Source` 缺少 `--into-playlist`
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 孤儿记录统计命令行

命令行 SHALL 支持只读 `--db-orphans` 与 `--db-orphans-json`：统计指向不存在曲目的孤儿记录（playlist_tracks、play_history、track_stats、play_log 行及 lyrics_offset.* 设置键）。文本输出逐类计数与汇总 `N orphan rows`，无孤儿时打印 `No orphan rows`；JSON 输出包含五类计数与总数字段的对象。统计模式 SHALL NOT 修改数据库。

#### Scenario: 统计孤儿记录

- **WHEN** 数据库含 2 条指向已删除曲目的历史行与 1 条孤儿歌词偏移设置，用户运行 `--db-orphans`
- **THEN** 输出包含各计数与汇总 `3 orphan rows`，数据库内容不变

#### Scenario: 无孤儿

- **WHEN** 数据库没有孤儿记录且用户运行 `--db-orphans`
- **THEN** 输出 `No orphan rows` 并退出 0

### Requirement: 孤儿记录清理命令行

命令行 SHALL 支持 `--prune-orphans`：在一个事务内删除全部孤儿记录并打印 `Removed N orphan rows`，无孤儿时打印 `No orphan rows`；`--dry-run` SHALL 只打印 `Would remove N orphan rows` 且不写入。清理 SHALL NOT 删除曲目、歌单、设置或历史中仍有效的记录。

#### Scenario: 清理孤儿记录

- **WHEN** 数据库含 2 条孤儿历史行与 1 条孤儿歌词偏移设置，用户运行 `--prune-orphans`
- **THEN** 删除这 3 条孤儿记录并输出 `Removed 3 orphan rows`，其余数据不变
- **AND** 再次运行 `--prune-orphans` 输出 `No orphan rows`

#### Scenario: 预览孤儿清理

- **WHEN** 存在孤儿记录且用户运行 `--prune-orphans --dry-run`
- **THEN** 输出 `Would remove N orphan rows` 且孤儿记录保持不变

### Requirement: 数据库压缩命令行

命令行 SHALL 支持 `--vacuum-db` 执行 SQLite `VACUUM` 压缩数据库文件并打印 `Vacuumed database`；`--dry-run` SHALL 只打印 `Would vacuum database` 且不修改文件。以上数据库维护模式彼此互斥并与其他一次性模式互斥（退出 2）。

#### Scenario: 压缩数据库

- **WHEN** 用户运行 `--vacuum-db`
- **THEN** 数据库文件被压缩且输出 `Vacuumed database`
- **WHEN** 用户运行 `--vacuum-db --dry-run`
- **THEN** 只输出 `Would vacuum database` 且不修改文件

#### Scenario: 模式互斥

- **WHEN** 用户同时传入 `--vacuum-db --db-orphans` 或 `--prune-orphans --stats`
- **THEN** 命令以 2 退出并输出可读错误

### Requirement: 命令行播放次数排序字段

命令行所有接受 `--sort-by` 的一次性排序与导出模式 SHALL 额外接受字段 `plays`（`--sort-playlist`、`--sort-queue`、`--list-tracks`、`--search`、`--playlist-tracks`、`--queue-tracks`、`--export-playlist`、`--export-queue`、`--list-favorites` 等）：曲目按累计播放次数从多到少排序，从未播放的曲目排在最后，次数相同回退默认艺术家 / 专辑顺序；配合 `--sort-desc` 时已播放曲目按次数从少到多排序、从未播放的曲目仍排在最后。帮助文本 SHALL 列出 `plays`；统计读取失败时输出可读错误并以 1 退出。

#### Scenario: 按播放次数排序歌单

- **WHEN** 歌单 Road 含播放 3 次的 A 与从未播放的 B，用户运行 `music-tui --sort-playlist Road --sort-by plays`
- **THEN** 歌单曲目重排为 A、B 并打印 `Sorted 2 tracks in Road by plays`

#### Scenario: 搜索列表按播放次数排序

- **WHEN** 曲库含播放 4 次的 A、播放 1 次的 B，用户运行 `music-tui --list-tracks --sort-by plays --sort-desc`
- **THEN** 输出顺序为 B、A

### Requirement: 队列保存为歌单过滤排序

`--save-queue-playlist <名称>` SHALL 接受 `--query <查询>`、`--sort-by <字段>`、`--sort-desc` 与 `--limit <N>` 修饰：先按共享搜索语义过滤队列中仍在曲库的曲目，再按指定排序字段（含 `plays`）与方向排序，最后截断到前 N 项，仅把结果保存为新歌单；`--dry-run` SHALL 按同一处理打印 `Would save N tracks to <名称>` 且不写入；过滤结果为空时 SHALL 仍创建空歌单并打印 `Saved 0 tracks to …`。`--query` 为空或 `--sort-by` 字段非法等参数错误 SHALL 以退出码 2 退出。

#### Scenario: 过滤后保存队列

- **WHEN** 队列含 a、b、c 且用户运行 `--save-queue-playlist Picked --query "a c"`
- **THEN** 新歌单只包含匹配的曲目并输出 `Saved N tracks to Picked`

#### Scenario: 排序截断与试运行

- **WHEN** 队列含 b、a 且用户运行 `--save-queue-playlist Picked --sort-by title --limit 1 --dry-run`
- **THEN** 只输出 `Would save 1 tracks to Picked` 且不创建歌单

#### Scenario: 空过滤结果

- **WHEN** 查询不匹配队列中的任何曲目且用户运行 `--save-queue-playlist Picked --query zzz`
- **THEN** 创建空歌单并输出 `Saved 0 tracks to Picked`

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

### Requirement: 曲目 JSON 输出统一包含评分

命令行所有曲目级 JSON 输出 SHALL 在每个曲目对象中包含整数 `rating` 字段（0–5，未评分为 0，越界值按 0–5 截断），且 SHALL NOT 移除或重命名既有字段：`--search-json`、`--list-tracks-json`、`--playlist-tracks-json`、`--list-favorites-json`、`--playlist-diff-json`、`--queue-json`（仅存在于曲库的条目）、`--history-json`、`--top-played-json`、`--missing-files-json`、`--duplicate-report-json`（每个成员）、`--play-log-json` 与 `--session-json`（`last_track`）。`--queue-json` 的缺失条目（仅 `id` 与 `missing`）与 `--session-json` 缺失曲目时的 `last_track: null` 保持不变；文本输出与 M3U/CSV 导出 SHALL NOT 变化。

#### Scenario: 搜索与曲库列表 JSON 输出评分

- **WHEN** 曲库中曲目 A 评分为 4、曲目 B 未评分，用户运行 `music-tui --search-json ""` 或 `--list-tracks-json`
- **THEN** 输出数组中 A 的对象含 `"rating":4`，B 的对象含 `"rating":0`

#### Scenario: 歌单与队列 JSON 输出评分

- **WHEN** 歌单 Road 含评分为 3 的曲目且队列含该曲目与一个已删除曲目 ID，用户运行 `music-tui --playlist-tracks-json Road` 与 `--queue-json`
- **THEN** 歌单曲目对象与队列中该曲目的对象含 `"rating":3`，队列中缺失条目仍只含 `id` 与 `missing`

#### Scenario: 历史、统计与重复报告 JSON 输出评分

- **WHEN** 评分为 5 的曲目有播放记录且存在重复组，用户运行 `--history-json`、`--top-played-json`、`--play-log-json`、`--duplicate-report-json` 或 `--session-json`
- **THEN** 对应曲目对象（含重复组成员与 `last_track`）均含 `"rating":5`

### Requirement: 历史与最常播放命令行评分排序字段

`--sort-by-field` SHALL 额外接受字段 `rating` 用于 `--history`、`--history-json`、`--top-played` 与 `--top-played-json`：已评分曲目按评分从高到低稳定排列，未评分曲目排在最后；配合 `--sort-desc` 时已评分曲目按评分从低到高排列、未评分曲目仍排在最后。帮助文本与 `--completion` 的 `sort-by-field` 候选 SHALL 列出 `rating`。

#### Scenario: 最近播放按评分排序

- **WHEN** 历史含 4 星的 A、2 星的 B 与未评分的 C，用户运行 `music-tui --history --sort-by-field rating`
- **THEN** 输出顺序为 A、B、C

#### Scenario: 最常播放按评分倒序

- **WHEN** 统计含 4 星的 A 与 2 星的 B 及未评分的 C，用户运行 `music-tui --top-played --sort-by-field rating --sort-desc`
- **THEN** 输出顺序为 B、A、C

### Requirement: 曲库统计包含文件大小与评分分布

`--stats` 文本输出 SHALL 在 `Tracks: <N>` 之后包含 `Total size: <大小>`（文件大小合计，按 `library.FormatFileSize` 格式如 `1.5 GB`、`512 B`；合计不大于 0 时为空值 `Total size: `），并在 `Play log entries:` 之后包含 `Rated: <已评分数>/<曲目总数>` 与 `Rating distribution: 5★ <n>, 4★ <n>, 3★ <n>, 2★ <n>, 1★ <n>, 0★ <n>`（固定 5★ 到 0★ 六档，缺失档位为 0，空库全 0）。`--stats-json` SHALL 在既有字段之外包含整数 `rated`（评分大于 0 的曲目数）与对象 `rating_distribution`（键 `"0"` 到 `"5"` 全部存在并给出数量）。既有行与字段顺序 SHALL 保持不变。

#### Scenario: 文本统计包含大小与评分分布

- **WHEN** 曲库有 2 首曲目共 2 MiB，其中 1 首评 5 星、1 首评 2 星且第三首未评分不存在，用户运行 `music-tui --stats`
- **THEN** 输出含 `Total size: 2 MB`、`Rated: 2/2` 与 `Rating distribution: 5★ 1, 4★ 0, 3★ 0, 2★ 1, 1★ 0, 0★ 0`

#### Scenario: JSON 统计包含评分分布

- **WHEN** 同上状态用户运行 `music-tui --stats-json`
- **THEN** `rated` 为 2 且 `rating_distribution` 中 `"5"` 为 1、`"2"` 为 1、其余为 0

#### Scenario: 空库统计

- **WHEN** 曲库没有曲目且用户运行 `music-tui --stats`
- **THEN** 输出 `Total size: `（空值）、`Rated: 0/0` 与六档全 0 的评分分布

### Requirement: 收听统计包含收听曲目数

`--listening-stats` 文本输出 SHALL 在 `Total listening time:` 之后包含 `Tracks listened: <N>` 行：N 为当前 `--query` 与时间窗口下出现在播放日志中且仍存在于曲库的不同曲目数（空日志为 0）；`--listening-stats-json` SHALL 在既有字段之外包含整数 `tracks_listened`，取值规则相同。其余行与字段保持不变。

#### Scenario: 文本与 JSON 输出收听曲目数

- **WHEN** 播放日志含 3 条播放记录覆盖 2 首仍在曲库的曲目，用户运行 `music-tui --listening-stats`
- **THEN** 输出在 `Total listening time:` 之后包含 `Tracks listened: 2`
- **WHEN** 用户运行 `music-tui --listening-stats-json --query s:miles`
- **THEN** JSON 的 `tracks_listened` 为匹配且被播放过的曲目数

#### Scenario: 空日志

- **WHEN** 播放日志为空且用户运行 `music-tui --listening-stats`
- **THEN** 输出 `Tracks listened: 0`

### Requirement: 曲目信息包含 ReplayGain 字段

`--track-info` SHALL 在 `Audio` 行之后于曲目存在非零 ReplayGain 增益时输出 `Replay gain: <曲目增益> dB / <专辑增益> dB` 行（仅一侧非零时只显示该侧，数值保留至多两位小数），两个增益均为 0 时 SHALL NOT 输出该行；`--track-info-json` SHALL 始终包含数值字段 `replay_gain_db` 与 `replay_album_gain_db`（未打标签为 0）。

#### Scenario: 文本输出增益行

- **WHEN** 曲目曲目增益为 -6.5、专辑增益为 -5 时运行 `--track-info`
- **THEN** 输出包含 `Replay gain: -6.5 dB / -5 dB`

#### Scenario: 无标签省略行

- **WHEN** 曲目两个增益均为 0 时运行 `--track-info`
- **THEN** 输出不含 `Replay gain` 行

#### Scenario: JSON 输出增益字段

- **WHEN** 曲目曲目增益为 1.25、专辑增益为 0 时运行 `--track-info-json`
- **THEN** JSON 对象含 `"replay_gain_db": 1.25` 与 `"replay_album_gain_db": 0`

### Requirement: 统计与会话信息中的完成度与续播数

`--stats` 在 `Total duration:` 之后输出 `Completion: <pct>%`（已播放过至少
一次曲目的总时长占曲库总时长的百分比，保留一位小数，空库或无时长时为
`0.0%`），在 `Rating distribution:` 之后输出 `Resume positions: <N>`（曲库内
仍有保存续播位置的曲目数）；`--stats-json` 增加 `listened_duration_ms`、
`completion_percent` 与 `resume_positions`。`--session` 输出
`Resume positions: <N>`，`--session-json` 增加 `resume_positions`。系统 MUST
按上述规则执行。

#### Scenario: 统计完成度
- **WHEN** 曲库两首各 100 秒的曲目中有一首播放过
- **THEN** `--stats` 输出 `Completion: 50.0%`，JSON 中 `completion_percent` 为 50

#### Scenario: 续播数统计
- **WHEN** 曲库中两首曲目保存了续播位置
- **THEN** `--stats` 输出 `Resume positions: 2`，`--session-json` 的 `resume_positions` 为 2

### Requirement: CLI 最近播放排序字段

CLI 的 `--sort-by <字段>` SHALL 接受 `last_played`：已播放曲目按最近一次
播放时间从新到旧排列，从未播放的曲目排在最后，`--sort-desc` 时已播放曲目
反转为最久未播在前且从未播放的曲目仍在最后；字段候选补全 SHALL 包含
`last_played`。

#### Scenario: CLI 按最近播放排序
- **WHEN** 用户运行 `--list-tracks --sort-by last_played`
- **THEN** 输出按最近播放时间从新到旧排列且未播放曲目在最后

### Requirement: CLI 队列跳过标记

CLI SHALL 提供可重复的 `--queue-skip <路径>` 与 `--queue-unskip <路径>`
旗标：前者把仍在持久化队列中的对应曲库曲目标记为跳过（写入 `queue_skipped`
设置），后者清除其跳过标记；未知路径或不在队列中的路径 MUST 被忽略且不报错。
命令 SHALL 打印 `Skipped N queued tracks` / `Unskipped N queued tracks`
（`--dry-run` 时打印 `Would skip ...` / `Would unskip ...` 且不写入）；两个
旗标可同时使用（同一路径同时出现时以取消跳过为准）；与其他模式组合时 MUST
以退出码 2 退出。

#### Scenario: 标记与取消跳过
- **WHEN** 队列包含曲目 A、B，用户运行 `--queue-skip B` 后再运行 `--queue-unskip B`
- **THEN** 第一次打印 `Skipped 1 queued tracks` 且 `--queue-json` 中 B 的 `skipped` 为 true，第二次打印 `Unskipped 1 queued tracks` 且 B 的 `skipped` 为 false

#### Scenario: 忽略未知或未入队路径
- **WHEN** 用户运行 `--queue-skip /not/in/library.mp3` 或对未入队曲目执行 `--queue-skip`
- **THEN** 打印 `Skipped 0 queued tracks` 且不改变 `queue_skipped`

#### Scenario: 预览模式不写入
- **WHEN** 用户运行 `--queue-skip B --dry-run`
- **THEN** 打印 `Would skip 1 queued tracks` 且 `queue_skipped` 保持不变

### Requirement: CLI 相对调整歌词偏移

CLI SHALL 提供 `--lyrics-offset-add <毫秒>` 修饰旗标，与 `--lyrics-offset`、
`--lyrics-offset-search`、`--lyrics-offset-playlist` 之一同用时把目标偏移设为
该曲目当前已保存偏移（无则为 0）加上该增量并截断到 ±30000 毫秒，而不是设为
`--offset-ms`；与 `--offset-ms` 同用或缺少偏移设置模式时 MUST 以退出码 2 退出；
`--dry-run` SHALL 只打印 `Would set lyrics offset ...` 预览。

#### Scenario: 相对调整偏移
- **WHEN** 曲目已保存偏移 500 ms，用户运行 `--lyrics-offset <路径> --lyrics-offset-add 500`
- **THEN** 偏移变为 1000 ms 并打印 `Set lyrics offset for <标题> to +1.0s`

#### Scenario: 越界截断
- **WHEN** 当前偏移为 30000 ms 时运行 `--lyrics-offset <路径> --lyrics-offset-add 1000`
- **THEN** 偏移保持 30000 ms

### Requirement: 会话摘要包含队列跳过与外观设置

`--session` SHALL 在 `Queue: N tracks` 之后输出 `Queue skipped: N`（统计
`queue_skipped` 中仍在 `queue_ids` 内的条目数），并在 `Local view:` 之后输出
`Theme: <主题>` 与 `Icon set: <图标集>`；`--session-json` SHALL 增加
`queue_skipped`、`theme` 与 `icon_set` 字段。缺失设置时主题默认 `mocha`、
图标集使用默认图标集值。

#### Scenario: 显示跳过数与主题
- **WHEN** 队列中 1 条被标记跳过且主题设置为 `latte`
- **THEN** `--session` 输出 `Queue skipped: 1` 与 `Theme: latte`，JSON 中 `queue_skipped` 为 1 且 `theme` 为 `latte`

### Requirement: CLI 曲目信息歌词偏移字段

`--track-info` SHALL 在已保存非零歌词偏移时输出 `Lyrics offset: <±秒>s`
行；`--track-info-json` SHALL 始终包含整数 `lyrics_offset_ms`（毫秒，未设置
为 0）。

#### Scenario: JSON 包含偏移
- **WHEN** 曲目已保存 -1000 毫秒歌词偏移并运行 `--track-info-json`
- **THEN** JSON 中 `lyrics_offset_ms` 为 -1000 且文本输出包含 `Lyrics offset: -1.0s`

### Requirement: CLI 搜索入队首旗标

`--search-queue-next` SHALL 在帮助文本中列出且要求非空查询，并可与
`--dry-run`、`--sort-by`、`--sort-desc`、`--limit` 组合使用。

#### Scenario: 帮助可见
- **WHEN** 运行 `--help`
- **THEN** 输出包含 `--search-queue-next`

### Requirement: CLI 清空队列并清除跳过标记

`--clear-queue` SHALL 清空持久化播放队列（`queue_ids` 写为空数组）并同时清空
`queue_skipped` 跳过标记，打印 `Cleared N queued tracks`（`--dry-run` 只打印
`Would clear N queued tracks`）；不得遗留过期跳过标记。`--clear-queue-skipped`
SHALL 只清除持久化队列的全部跳过标记（`queue_ids` 不变），打印
`Cleared N skip markers`（`--dry-run` 只打印 `Would clear N skip markers`）；
两者与其他一次性模式组合时 MUST 以退出码 2 退出。系统 MUST 按上述规则执行。

#### Scenario: 清空队列清除标记
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过时运行 `--clear-queue`
- **THEN** 打印 `Cleared 2 queued tracks`，`queue_ids` 为 `[]` 且 `queue_skipped` 为空

#### Scenario: 只清除跳过标记
- **WHEN** 队列 `[A, B]` 中 B 被标记跳过时运行 `--clear-queue-skipped`
- **THEN** 打印 `Cleared 1 skip markers`，`queue_skipped` 为空且 `queue_ids` 仍为 `[A, B]`

### Requirement: CLI 按歌单或搜索批量跳过队列曲目

CLI SHALL 提供可重复的 `--queue-skip-playlist <歌单名>` 与
`--queue-skip-search <查询>` 旗标，把目标歌单的曲目或按共享搜索语义在曲库中
命中的曲目里仍在持久化队列的条目标记为跳过（写入 `queue_skipped`，按队列
顺序输出）；未知歌单 MUST 以退出码 1 退出，空名称或空白查询 MUST 以退出码 2
退出；两个旗标可与 `--queue-skip` / `--queue-unskip` 任意组合为同一次操作
（脚本先跳过再取消跳过，同一曲目同时命中时以取消跳过为准），命中但未入队的
曲目忽略；输出 `Skipped N queued tracks` / `Unskipped N queued tracks` 各一次
（仅打印出现的旗标对应行，`N` 只计状态实际变化的条目），`--dry-run` MUST
只打印 `Would skip N queued tracks` / `Would unskip N queued tracks` 且不写库；
与其他一次性模式组合时 MUST 以退出码 2 退出。

#### Scenario: 按歌单跳过
- **WHEN** 队列包含歌单 Road 中的曲目 A 与曲目 B，运行 `--queue-skip-playlist Road`
- **THEN** 打印 `Skipped 2 queued tracks` 且 `--queue-json` 中 A、B 的 `skipped` 为 true

#### Scenario: 按搜索跳过并与取消跳过组合
- **WHEN** 队列包含 Alpha、Beta，运行 `--queue-skip-search alpha --queue-unskip <Alpha 路径>`
- **THEN** 打印 `Skipped 1 queued tracks` 与 `Unskipped 1 queued tracks`，最终 Alpha 未跳过而其他命中曲目被跳过

#### Scenario: 未知歌单与空值
- **WHEN** 运行 `--queue-skip-playlist Missing` 或 `--queue-skip-search "   "`
- **THEN** 分别以退出码 1 与 2 退出且不修改 `queue_skipped`

#### Scenario: 预览模式
- **WHEN** 运行 `--queue-skip-search alpha --dry-run`
- **THEN** 打印 `Would skip 1 queued tracks` 且 `queue_skipped` 保持不变

### Requirement: 歌单列表按缺失曲目数排序

`--list-playlists[-json]` 与 `--sort-playlists` 的 `--sort-by` SHALL 额外接受
字段 `missing`：按缺失曲目数降序排序（相同缺失数保持原顺序），
`--sort-desc` 时反转结果；`--sort-playlists --sort-by missing` 持久化新顺序并
继续打印既有摘要行。帮助文本与补全候选 MUST 列出 `missing`。系统 MUST 按上述
规则执行。

#### Scenario: 按缺失曲目数排序
- **WHEN** 歌单 A 缺 2 首、歌单 B 缺 0 首，用户运行 `--list-playlists-json --sort-by missing`
- **THEN** A 排在 B 之前

#### Scenario: 持久化排序
- **WHEN** 歌单顺序为 Alpha（缺 1 首）、Beta（缺 0 首），用户运行 `--sort-playlists --sort-by missing`
- **THEN** 顺序变为 Alpha、Beta 并打印 `Sorted 2 playlists`

### Requirement: CLI 记录播放历史

CLI SHALL 提供可重复的 `--record-play <路径>` 与 `--record-play-search <查询>`：
对仍在曲库中的对应曲目（查询按共享搜索语义匹配，去重保序）各记录一次完整
播放（更新最近播放历史、累计播放统计的计数与最近播放时间并追加播放日志），
使用与 TUI 播放相同的写入规则，并打印 `Recorded N plays for M tracks`；可选
修饰旗标 `--played-at <Unix 秒>` SHALL 指定播放时间（缺省为当前时间，非整数
或负数退出 2）；`--dry-run` MUST 只打印 `Would record N plays for M tracks`
且不写库；未知路径 MUST 以退出码 1 退出且不写入任何记录；路径/查询为空或与
其他一次性模式组合时 MUST 以退出码 2 退出；帮助输出 SHALL 列出这些选项。

#### Scenario: 记录一次播放
- **WHEN** 曲库含曲目 A，用户运行 `--record-play <A 路径>`
- **THEN** 打印 `Recorded 1 plays for 1 tracks`，`--history` 与 `--stats` 反映该次播放

#### Scenario: 预览模式不写入
- **WHEN** 用户运行 `--record-play <A 路径> --dry-run`
- **THEN** 打印 `Would record 1 plays for 1 tracks` 且播放历史与统计不变

#### Scenario: 按查询批量记录并指定时间
- **WHEN** 曲库含 A、B 两首匹配 `jazz`，用户运行 `--record-play-search jazz --played-at 1700000000`
- **THEN** 两首曲目各记录一次播放且最近播放时间为指定时刻

#### Scenario: 未知路径
- **WHEN** 用户运行 `--record-play /not/in/library.mp3`
- **THEN** 以退出码 1 退出且不写入任何记录

### Requirement: 收听排行条数命令行旗标

命令行 SHALL 支持修饰旗标 `--listening-stats-top <N>`：`N` 必须为正整数（夹紧到 1..50）且只能与 `--listening-stats` 或 `--listening-stats-json` 一起使用（否则以退出码 2 退出并输出可读错误）。提供时 SHALL 以该值覆盖该次调用的收听排行条数上限（默认读取设置 `listening_stats_top_limit`，缺失或非法回退 5），同时作用于文本统计、JSON 统计与 `--listening-stats-export-artists/albums/genres` 导出；帮助输出 SHALL 列出该选项。

#### Scenario: 指定排行条数为 10

- **WHEN** 播放日志覆盖 12 位不同艺术家，用户运行 `music-tui --listening-stats --listening-stats-top 10`
- **THEN** 文本输出包含 10 行 `Top artist:` 且退出码为 0

#### Scenario: 单独使用被拒绝

- **WHEN** 用户单独传入 `--listening-stats-top 10`，或传入非正整数 `abc` 或 `0`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 会话摘要包含歌词偏移步长

`--session` SHALL 在 `Recent plays limit: <N>` 之后输出 `Lyrics offset step: <N>ms`（`lyrics_offset_step` 缺失、非法按 500ms，越界夹紧 50..5000ms）；`--session-json` SHALL 增加整数 `lyrics_offset_step_ms`（同样规则）。`--session` 与 `--session-json` 仍为只读模式，不修改数据。

#### Scenario: 默认步长

- **WHEN** 全新数据库运行 `--session` 与 `--session-json`
- **THEN** 文本输出包含 `Lyrics offset step: 500ms`，JSON 的 `lyrics_offset_step_ms` 为 500

#### Scenario: 已保存步长

- **WHEN** 设置 `lyrics_offset_step` 为 `1000` 时运行 `--session-json`
- **THEN** `lyrics_offset_step_ms` 为 1000

### Requirement: CLI 按歌单或搜索批量取消跳过队列曲目

CLI SHALL 提供可重复的 `--queue-unskip-playlist <歌单名>` 与 `--queue-unskip-search <查询>` 旗标，清除目标歌单曲目或共享搜索命中曲目中仍在持久化队列的条目的跳过标记并写回 `queue_skipped`。未知歌单 MUST 以退出码 1 退出且不写库，空名称或空白查询 MUST 以退出码 2 退出；与其他一次性模式组合时 MUST 以退出码 2 退出；命中但未入队的曲目忽略。

#### Scenario: 按歌单取消跳过

- **WHEN** 队列包含歌单 Road 中的曲目 A 与曲目 B 且二者均被标记跳过，运行 `--queue-unskip-playlist Road`
- **THEN** 打印 `Unskipped 2 queued tracks` 且 `--queue-json` 中 A、B 的 `skipped` 为 false

#### Scenario: 未知歌单与空值

- **WHEN** 运行 `--queue-unskip-playlist Missing` 或 `--queue-unskip-search "   "`
- **THEN** 分别以退出码 1 与 2 退出且不修改 `queue_skipped`

### Requirement: CLI 取消跳过与跳过旗标组合

批量取消跳过旗标 SHALL 可与 `--queue-skip`、`--queue-skip-playlist`、`--queue-skip-search` 与 `--queue-unskip` 组合为同一次操作：先执行全部跳过再执行全部取消跳过，同一曲目同时命中时以取消跳过为准。输出 `Skipped N queued tracks` 与 `Unskipped N queued tracks`（仅打印出现旗标对应的行，`N` 只计状态实际变化的条目）；`--dry-run` MUST 只打印 `Would skip N queued tracks` / `Would unskip N queued tracks` 且不写库。

#### Scenario: 按搜索取消跳过并与跳过组合

- **WHEN** 队列包含 Alpha、Beta 且均被标记跳过，运行 `--queue-skip-search beta --queue-unskip-search alpha`
- **THEN** 打印 `Skipped 1 queued tracks` 与 `Unskipped 1 queued tracks`，最终 Alpha 未跳过而 Beta 被跳过

#### Scenario: 预览模式

- **WHEN** 运行 `--queue-unskip-search alpha --dry-run`
- **THEN** 打印 `Would unskip 1 queued tracks` 且 `queue_skipped` 保持不变

### Requirement: 清理重复副本命令行

命令行 SHALL 支持一次性模式 `--prune-duplicates`：打开本地数据库后按与 `--duplicate-report` 相同的重复身份对曲库分组，对每个组保留最佳格式成员（质量同者取先出现者），删除其余副本的曲目行并清理其歌单行、播放历史、累计统计、播放日志、续播位置与歌词偏移引用，打印 `Removed N duplicate tracks` 并退出 0；不删除磁盘音频文件。组合 `--query <查询>`、`--sort-by identity|count|quality`（及 `--sort-desc`）与 `--limit <N>` 时，仅对过滤、排序并按组数截断后显示的组执行清理。该模式与其他一次性模式互斥（退出码 2）；SHALL NOT 启动 TUI 或初始化音频。

#### Scenario: 清理重复副本

- **WHEN** 曲库含同一歌曲的 MP3 与 FLAC 两个版本（另有若干不重复曲目），用户运行 `music-tui --prune-duplicates`
- **THEN** 删除 MP3 副本的曲目行及其歌单、历史、统计、播放日志、续播位置与歌词偏移引用，保留 FLAC 与不重复曲目，打印 `Removed 1 duplicate tracks` 并退出 0
- **WHEN** 再次运行 `music-tui --prune-duplicates`
- **THEN** 打印 `Removed 0 duplicate tracks` 并退出 0

#### Scenario: 按查询与数量限制清理

- **WHEN** 曲库有两个重复组，用户运行 `music-tui --prune-duplicates --query "s:X" --limit 1`
- **THEN** 只清理匹配查询且排序截断后显示的那一组副本，其余组保持 2 个及以上成员

#### Scenario: 试运行

- **WHEN** 用户运行 `music-tui --prune-duplicates --dry-run`
- **THEN** 只打印 `Would remove N duplicate tracks` 并退出 0，曲库、引用与队列均不改变

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--prune-duplicates` 与 `--stats` 或 `--duplicate-report`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 清理重复副本同步持久化队列

`--prune-duplicates` 删除副本后 SHALL 从持久化播放队列 `queue_ids` 中剔除被删副本的 ID 并保持其余条目顺序，同时移除 `queue_skipped` 中指向被删 ID 的跳过标记；删除失败或 `--dry-run` 时 MUST NOT 修改队列设置。

#### Scenario: 队列与跳过标记同步清理

- **WHEN** 队列为 `[best, copy, other]` 且 `copy` 与 `other` 均被标记跳过，用户运行 `music-tui --prune-duplicates`
- **THEN** `queue_ids` 变为 `[best, other]`，`queue_skipped` 只保留 `other`

#### Scenario: 试运行不改队列

- **WHEN** 队列含一个将被清理的副本，用户运行 `music-tui --prune-duplicates --dry-run`
- **THEN** `queue_ids` 与 `queue_skipped` 保持不变

### Requirement: 队列按重复身份清理副本命令行

命令行 SHALL 支持一次性模式 `--queue-prune-duplicates`：打开本地数据库后读取持久化队列 `queue_ids`，把其中仍在曲库的条目按与重复曲目报告相同的歌曲身份（小写显示艺术家、专辑、标题）分组；对成员数大于等于 2 的组保留音质最高的条目（同音质取队列中最先出现者），移除该组其余条目并写回 `queue_ids`；不在曲库的悬空 ID 与不重复条目保持原有相对顺序与位置。被移除 ID 在 `queue_skipped` 中的跳过标记 SHALL 同步移除（其余标记保持顺序）。无重复时队列与跳过标记不变并打印 `Removed 0 duplicate tracks from the queue`；有移除时打印 `Removed N duplicate tracks from the queue` 并退出 0。该模式与其他一次性模式互斥（退出码 2）；SHALL NOT 启动 TUI。

#### Scenario: 保留最佳格式条目并移除副本

- **WHEN** 持久化队列为同一歌曲的 MP3 与 FLAC 两个条目、另有一首不重复曲目和一个悬空 ID，用户运行 `music-tui --queue-prune-duplicates`
- **THEN** 队列移除 MP3 条目、保留 FLAC 条目，不重复曲目与悬空 ID 保持原位置，打印 `Removed 1 duplicate tracks from the queue` 并退出 0

#### Scenario: 同步清理跳过标记

- **WHEN** 队列为 `[flac, mp3, solo]` 且 `mp3` 与 `solo` 均标记跳过，用户运行 `music-tui --queue-prune-duplicates`
- **THEN** `queue_ids` 变为 `[flac, solo]`，`queue_skipped` 只保留 `solo`

#### Scenario: 试运行与无重复

- **WHEN** 用户运行 `music-tui --queue-prune-duplicates --dry-run`
- **THEN** 只打印 `Would remove N duplicate tracks from the queue` 并退出 0，`queue_ids` 与 `queue_skipped` 不变
- **WHEN** 队列没有同一身份的多条目时运行 `--queue-prune-duplicates`
- **THEN** 打印 `Removed 0 duplicate tracks from the queue` 并退出 0

#### Scenario: 模式冲突

- **WHEN** 用户同时传入 `--queue-prune-duplicates` 与 `--queue-tracks` 或 `--dedupe-queue`
- **THEN** 以 2 退出并输出可读错误
