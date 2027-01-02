## MODIFIED Requirements

### Requirement: 歌词格式解析

带时间戳的歌词 SHALL 解析为按时间排序的同步行；无有效时间戳的歌词 SHALL 作为纯文本静态行展示；空行 SHALL 被丢弃。LRC 的 `[offset:±ms]` 元数据标签 SHALL 按社区约定调整所有同步行时间：正值让歌词提前（时间戳减去该毫秒数），负值让歌词延后（时间戳加上其绝对值），调整后小于零的时间戳 SHALL 夹紧为零；同一文件多个有效 offset 标签 SHALL 以最后一个为准，非法值 SHALL 视为零；该标签对所有 LRC 变体（多时间戳、逐字、Enhanced）生效，对纯文本与 SRT 无效。

#### Scenario: 同步歌词解析

- **WHEN** 歌词文件包含多个带时间戳的行且顺序打乱
- **THEN** 按时间升序排列后展示

#### Scenario: 纯文本歌词

- **WHEN** 歌词内容没有任何有效时间戳
- **THEN** 所有行以静态方式显示
- **AND** 不进行当前行高亮

#### Scenario: UTF-8 BOM 文件

- **WHEN** LRC 或 SRT 歌词文件以 UTF-8 BOM 开头
- **THEN** 解析器忽略 BOM 并正常解析首行/首块时间戳与文本

#### Scenario: 正偏移提前歌词

- **WHEN** LRC 文件包含 `[offset:+500]` 与 `[00:01.00]前奏`、`[00:02.00]主歌`
- **THEN** 两行时间戳分别为 500ms 与 1500ms

#### Scenario: 正偏移提前并夹紧为零

- **WHEN** LRC 文件包含 `[offset:+1500]` 与 `[00:01.00]前奏`、`[00:03.00]副歌`
- **THEN** 两行时间戳分别为 0ms 与 1500ms

#### Scenario: 负偏移延后歌词

- **WHEN** LRC 文件包含 `[offset:-1500]` 与 `[00:01.00]前奏`、`[00:03.00]副歌`
- **THEN** 两行时间戳分别为 2500ms 与 4500ms

#### Scenario: 非法或重复偏移标签

- **WHEN** LRC 文件依次包含 `[offset:abc]`、`[offset:+250]`、`[offset:-100]` 与同步行
- **THEN** 使用最后一个有效值 -100（歌词延后 100ms）且不把标签行当作歌词文本

#### Scenario: offset 行不参与纯文本

- **WHEN** 歌词只有 `[offset:+500]` 标签行与若干无时间戳纯文本行
- **THEN** 仍按纯文本静态展示且不应用偏移
