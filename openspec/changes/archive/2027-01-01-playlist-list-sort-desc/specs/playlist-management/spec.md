## MODIFIED Requirements

### Requirement: 歌单列表排序

歌单列表层（歌单列表层作用域）的 `playlist.list_sort`（`o`）SHALL 按字段循环排序收藏之外的歌单并立即持久化：`name`（不区分大小写升序）→ `tracks`（曲目数降序）→ `duration`（总时长降序）→ `added`（创建时间升序，零时间最后）→ 回到 `name`，排序稳定；内置收藏歌单固定在首位；光标 SHALL 跟随排序前选中的歌单，过滤生效时 SHALL 重算过滤结果并作用于真实歌单；状态栏 SHALL 显示 `Sort: <字段名>` 本地化提示。非收藏歌单不超过 1 个时 SHALL 为静默 no-op（不改变顺序、不覆盖既有撤销快照、不显示提示）。排序 SHALL 纳入 5 秒撤销窗口（`playlist.undo_delete`），撤销恢复排序前的完整顺序并把光标定位到排序前选中的歌单；窗口过期或列表在排序后被修改时 SHALL 提示已过期且不改变顺序。

#### Scenario: 按名称排序

- **WHEN** 歌单列表为 Favorites、Charlie、Alpha、Bravo，用户在歌单列表层选中 Charlie 按 `o`
- **THEN** 顺序变为 Favorites、Alpha、Bravo、Charlie 并持久化，光标停在 Charlie，状态提示 `Sort: Name`（中文 `排序：名称`）

#### Scenario: 循环字段与撤销

- **WHEN** 用户再按 `o` 两次（`tracks` → `duration`）后 5 秒内按 `u`
- **THEN** 歌单顺序恢复为按 `tracks` 排序后的状态并持久化，光标停在排序前选中的歌单

#### Scenario: 仅一个非收藏歌单为空操作

- **WHEN** 收藏之外只有 1 个歌单时用户按 `o`
- **THEN** 列表、撤销快照与状态消息均不变

## ADDED Requirements

### Requirement: 歌单列表倒序排序

歌单列表层的 `playlist.list_sort_desc`（`O`）SHALL 反转当前排序字段的比较方向并重排收藏之外的歌单：未选过排序字段时按 `name` 倒序排序，此后在正序与倒序间切换。倒序时顺用于名称（不区分大小写）、曲目数、总时长与创建时间；零时间仍排最后，排序稳定且内置收藏固定首位。倒序排序 SHALL 立即持久化，光标 SHALL 跟随排序前的歌单，过滤结果 SHALL 重算，状态栏 SHALL 显示带 `↓` 标记的本地化提示，并 SHALL 纳入 5 秒撤销窗口；非收藏歌单不超过 1 个时 SHALL 为静默 no-op。

#### Scenario: 歌单列表倒序排序

- **WHEN** 歌单列表为 Favorites、Charlie、Alpha、Bravo，用户在歌单列表层按 `O`
- **THEN** 非收藏歌单按名称倒序排列为 Charlie、Bravo、Alpha（Favorites 仍在首位）并持久化，状态提示 `Sort: Name ↓`
- **AND** 再按 `O` 恢复为 Alpha、Bravo、Charlie

#### Scenario: 倒序当前字段

- **WHEN** 用户先按 `o` 按 `tracks` 排序后按 `O`
- **THEN** 非收藏歌单按曲目数从少到多排列，光标停在同一歌单，5 秒内按 `u` 可撤销
