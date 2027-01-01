## MODIFIED Requirements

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
