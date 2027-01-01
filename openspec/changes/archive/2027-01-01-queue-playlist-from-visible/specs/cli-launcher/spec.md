## ADDED Requirements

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
