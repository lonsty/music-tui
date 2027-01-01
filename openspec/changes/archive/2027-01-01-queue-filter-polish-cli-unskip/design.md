# Design

## 队列隐藏跳过芯片与空态

- 新增辅助 `queueSkippedTotalCount()` 统计仍未离开队列的跳过条目数（与
  `len(a.skipped)` 一致但排除已不在队列的 ID），以及 `queueHideSkippedChip()`：
  在 `qHideSkipped` 为真且计数 > 0 时输出 `  <模板>  ❮M❯` 形式芯片（沿用
  `overlayFavoritesOnlyChip` 的黄色样式与 `renderChip(actionQueueToggleHideSkipped)`），
  Ascii profile 只输出纯文本。
- 标题宽度预算：先算 `prefixW`（标题 + 搜索芯片），只有
  `prefixW + chipW <= innerW` 时才追加，避免挤掉总时长；隐藏芯片使用
  `queue_hidden_chip`（`⊘ %d hidden` / `⊘ 已隐藏 %d`）。
- 隐藏跳过生效时可见跳过数恒为 0，原有 `queue_skip_count` 徽章自然不显示；两者
  互斥。总时长标签在宽度不足时继续按原规则省略。
- 空态：`rowAt` 中 `viewLen == 0` 时，若 `qQuery == ""` 且 `qHideSkipped` 为真，
  显示 `queue_hide_skipped_empty` + 换行 + `search_clear_hint` + 清除芯片
  （`actionClearFilter`）；否则保持原无结果空态。队列本身为空仍优先显示
  `queue_empty`。
- 备选方案：把隐藏计数并入 `queue_skip_count`（`⊘ N hidden`）——会改变既有徽章
  语义并影响 `TestQueueSkipRendersMarkerAndDims` 等断言，因此选择独立芯片。

## CLI 批量取消跳过

- 把 `runQueueSkip` 的参数收敛为 `queueSkipRequest` 结构体（skipPaths /
  skipPlaylists / skipQueries / unskipPaths / unskipPlaylists / unskipQueries），
  避免位置参数继续膨胀；`runQueueSkip(st, req, dryRun, stdout, stderr)`。
- 解析顺序：先收集 skip 目标（路径 → 歌单 → 搜索），再按队列顺序全部置为跳过并
  计数；随后收集 unskip 目标（路径 → 歌单 → 搜索），按队列顺序删除标记并计数。
  同一曲目同时命中时取消优先。歌单查找失败在写库前返回 1；空查询/空名称在参数
  校验阶段返回 2。
- 输出行：出现任意 skip 旗标时打印 `Skipped N queued tracks`；出现任意 unskip 旗标
  时打印 `Unskipped N queued tracks`；`--dry-run` 分别打印 `Would skip ...` /
  `Would unskip ...` 且不写库。冲突检查把新旗标并入 `--queue-skip` 组合分支。
- 复用 `--queue-skip-search` 的 `matchLibraryTracks` 共享搜索语义；新旗标加入
  `cliArgs`、帮助文本与 README CLI 表，shell 补全由遍历 `flag.FlagSet` 自动覆盖。
- 文档职责：行为契约为 `openspec/specs/playback-queue/spec.md` 与
  `openspec/specs/cli-launcher/spec.md`；用户文档 README 仅链接说明；变更记录写入
  CHANGELOG `[Unreleased]`。
