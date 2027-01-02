# 支持 LRC `[offset:±ms]` 全局时间标签

## Why

LRC 文件常带标准 `[offset:±ms]` ID 标签（如 `[offset:+500]`），按 LRC 约定
正值让歌词提前出现、负值让歌词延后出现；外部歌词编辑器与部分在线歌词源导出时
会写入该标签。当前解析器把 `[offset:…]` 当作未知元数据静默丢弃，导致这些歌词
整体错位，用户只能靠手动偏移补偿，且换一首带标签的曲目又要重新调整。

## What Changes

- LRC 解析器识别 `[offset:<整数>]` 元数据标签（毫秒，可带 `+`/`-` 符号，空白
  容忍），并把它应用到同一份歌词中所有带时间戳的行：按 LRC 约定正值让行时间
  提前（时间戳减去偏移量）、负值让行时间延后（时间戳加上偏移量绝对值）；结果
  时间戳夹紧到不小于 0；同一文件多个 `[offset:]` 以最后一个为准。
- 该标签对标准 LRC、多时间戳 LRC、QQ 逐字 LRC 与 Enhanced LRC 都生效；对纯
  文本回退与 SRT 无效；在线歌词（lrclib 返回的 LRC）与批量歌词导出同样应用。
- 非法值（非整数、空值、仅符号、小数）视为 0，不影响其余解析；同一文件出现
  多个 offset 标签（含非法标签）时以最后一个为准；时间戳全部被提前到 0 的歌词
  仍视为纯文本（与既有「任一行时间大于 0 即为同步」判定一致）。
- 规格增量：`lyrics-providers`（歌词格式解析新增 LRC offset 标签场景）。

## Capabilities

- `lyrics-providers`：LRC `[offset:±ms]` 全局时间标签解析与时间戳调整。

## Non-Goals

- 不解析 `[length:]` / `[re:]` / `[ve:]` 等其他元数据标签（继续忽略）。
- 不把 `[offset:]` 持久化为曲目偏移（`lyrics_offset` 设置），不改变状态栏偏移
  徽标语义；标签只作用于解析结果的时间戳。
- 不支持浮点毫秒或超过 32 位范围的偏移（溢出夹紧到解析器上限）。
- 不改变 SRT 解析与纯文本行为。

## Impact

- `internal/lyrics/lrc.go` 与相关测试（`internal/lyrics/lrc_test.go`、
  `internal/lyrics/parser_edge_test.go`）。
- 文档：`README.md` 歌词章节、`CHANGELOG.md`、`openspec/specs/lyrics-providers/spec.md`。
- 无 CLI 参数、按键或持久化设置变更。
