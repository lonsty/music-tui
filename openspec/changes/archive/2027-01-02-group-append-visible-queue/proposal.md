# 分组视图整批入队（`A`）

## Why

专辑 / 艺术家 / 曲风分组视图已有 `I` / `H` 把当前选中的单个分组整组追加到队尾
或下一首播放，但无法把当前显示的全部分组（分组视图当前过滤 / 时间窗口 / 仅收藏
筛选后可见的专辑、艺术家或曲风）一次整批加入队列。上一轮把 `A`
（`queue.append_visible`）扩展到了最近播放 / 最常播放 / 重复曲目 / 收听统计浮层，
分组视图仍缺少同等入口：用户想「把当前筛选出的全部专辑 / 艺术家 / 曲风按显示顺序
排队播放」只能逐组按 `I`。

## What Changes

- 键位注册表在分组视图作用域（`scopeGroup` / `scopeLocalGroups`）把
  `queue.append_visible` 绑定到 `A`；帮助浮层与 README 生成键位表同步列出。
- 分组视图按 `A`：把当前可见的分组（专辑 / 艺术家 / 曲风视图各自的分组列表，已
  应用搜索过滤、最近添加窗口、仅收藏筛选与格式偏好）按显示顺序依次遍历，每个分组
  内按组内当前顺序收集全部仍在曲库的曲目 ID，组成一个列表后整批追加到队尾。
- 语义复用 `appendVisibleIDsToQueue`：跳过空 ID、列表内重复 ID 与已在队列中的
  ID；无新增时队列与既有撤销快照不变并提示 `Already in the queue`（无可见分组或
  分组无有效曲目时静默 no-op）；有新增时记录一次 5 秒撤销快照并提示
  `Queued N tracks`。
- 规格增量：`keybinding-system`（MODIFIED 可见曲目整批入队键位）、
  `library-browsing`（ADDED 分组视图整批入队）。

## Capabilities

- `keybinding-system`：分组视图作用域 `A` 绑定 `queue.append_visible`。
- `library-browsing`：分组视图（专辑 / 艺术家 / 曲风）整批入队。

## Non-Goals

- 不改变单组 `I` / `H`、整组播放 `P`、随机播放 `S`、导出 `w` / `W` 的既有语义。
- 不在分组下钻的曲目列表新增按键（下钻页已是本地曲目列表，既有 `A` 已覆盖）。
- 不修改队列持久化格式、跳过标记与撤销窗口。

## Impact

- `internal/tui/keymap.go`、`internal/tui/groups.go`
- 测试、`README.md`（生成键位表 + 特性行）、`CHANGELOG.md`、`openspec/specs/` 规格增量
