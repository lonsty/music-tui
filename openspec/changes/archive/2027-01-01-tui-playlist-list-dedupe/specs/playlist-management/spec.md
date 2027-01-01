## ADDED Requirements

### Requirement: 歌单列表全部去重

歌单列表层级触发 `playlist.list_dedupe_all`（`D`）SHALL 按与 `playlist.dedupe` 及 CLI `--dedupe-all-playlists` 相同的规则去重库中全部歌单（含内置收藏歌单：小写艺术家 / 专辑 / 标题身份，保留最高音质副本，音质相同保留首次出现），写回有变化的歌单顺序并刷新歌单列表的曲目计数；完成后状态栏显示本地化瞬态提示（包含去重歌单数与移除曲目数，2 秒自动清除）；没有任何歌单存在重复曲目时 SHALL 不改写任何歌单并显示本地化无重复提示。去重后 5 秒内触发 `playlist.undo` SHALL 按原顺序恢复全部被去重歌单的曲目；超过 5 秒或其后歌单被其他操作改变时 SHALL 不恢复并提示撤销已过期。去重 SHALL NOT 影响当前播放或队列。

#### Scenario: 去重全部歌单并撤销

- **WHEN** 歌单 Road 含重复曲目、其他歌单无重复，用户在歌单列表按 `D`
- **THEN** Road 移除重复副本并刷新曲目计数，状态栏显示去重歌单数与移除曲目数
- **WHEN** 5 秒内触发 `playlist.undo`
- **THEN** Road 恢复去重前的完整曲目顺序

#### Scenario: 无重复时不改写

- **WHEN** 所有歌单都没有重复曲目时用户在歌单列表按 `D`
- **THEN** 歌单顺序不变并显示本地化无重复提示
