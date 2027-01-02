# Design

## 现状

- `parseLRCReader` 逐行扫描，以 `[` 开头的行交给 `parseLRCLine`；括号内的标签
  只有 `parseTimestamp` 成功（形如 `mm:ss(.xxx)`）才算时间戳，其余（`ar:`、`ti:`、
  `by:`、`offset:` …）静默丢弃。
- 解析结果按时间升序排序后返回；调用方（TUI、`--lyrics-export`、
  `--export-all-lyrics`、lrclib 在线歌词）再叠加按曲目持久化的 `lyrics_offset`。

## 方案

1. 在 `parseLRCReader` 行循环内、调用 `parseLRCLine` 之前，先判断该行是否为
   `offset` 元数据行：去掉首尾空白后以 `[offset:`（不区分大小写）开头且包含
   `]`，括号内值的 `TrimSpace` 结果交给 `parseLRCOffsetMs` 解析；解析成功时
   记录 `offsetMs`（后面的覆盖前面的），不把该行交给 `parseLRCLine`。
2. `parseLRCOffsetMs`：接受可选前导 `+`/`-` 与 ASCII 数字；空串、仅符号或含
   其他字符返回 `ok=false`（视为 0）。数值在 `int64` 范围内累加；超过
   `±24h` 的毫秒值夹紧到 `±24h`，避免 `time.Duration` 溢出。
3. 排序后的时间戳转换：对每个 `Line` 令 `t = l.Time + (-offset) ms`
   （正值提前 = 减去偏移，负值延后 = 加上绝对值），小于 0 夹紧到 0。
   直接在返回前统一调整，避免逐行传递偏移参数；纯文本回退分支使用 `Line{Time:0}`
   不受影响。
4. 文档与注释更新：`parseLRC` 注释列表新增 `[offset:±ms]`，删除「Metadata
   tags silently ignored」中关于 offset 的隐含语义。

## 取舍

- 采用 LRC 社区约定的符号语义（`+` 提前、`-` 延后）。本应用保存的
  `lyrics_offset` 正值语义为「延后」，因此标签换算为时间戳时取反号；不改变
  `lyrics_offset` 的既有语义与 UI 提示。
- 夹紧到 0 而不是丢弃行：与导出/播放偏移的负值夹紧规则保持一致，避免整行消失。
- 不做 BOM 之外的字节清洗；标签大小写不敏感、空白容忍（`[offset: 250 ]`）。
- 标签行单独出现时不被当作纯文本行（`parseLRCLine` 对其返回 plain="" 本就是
  丢弃），所以行为与现状一致，只是额外提取数值。

## 文档职责

行为写入 `openspec/specs/lyrics-providers/spec.md`「歌词格式解析」的 Scenario；
README 歌词章节补充一句 `[offset:]` 支持说明；CHANGELOG `[Unreleased] ### Added`。
