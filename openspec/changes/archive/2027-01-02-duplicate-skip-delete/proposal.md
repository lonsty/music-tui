# 重复曲目浮层跳过最佳版本（X 删除重复成员）

## Why

重复曲目浮层（`7`）能列出每一组重复曲目并展示最佳格式成员，但只能播放、入队、收藏、导出或另存歌单；用户无法在 TUI 中直接清理重复项，必须退出到命令行逐条处理。成熟音乐库管理器在重复报告界面提供“保留最佳项、删除其余副本”的一键清理动作；本仓库已有统一身份判定（`library.DuplicateIdentity`）与最佳格式成员（`BestIndex`），补齐该动作可让重复报告闭环。

## What Changes

- 重复曲目浮层新增按键 `X`（`duplicates.remove_duplicates`）：对当前显示的每个重复组（遵守搜索过滤、仅收藏筛选与当前排序），保留组内最佳格式成员（`BestIndex`），把其余成员从曲库移除（数据库行及其孤儿引用：歌单行、历史、统计、播放日志、歌词偏移、续播位置），并把被移除的曲目 ID 从持久化播放队列 `queue_ids` 中剔除（保留仍存在的条目与队列顺序）。
- 组内成员数小于 2（无副本可移除）或没有可见组时不做任何改动并显示本地化提示；有副本被移除时状态栏显示包含移除数量的本地化提示，并刷新重复报告分组与所有依赖曲库的缓存。
- 移除 SHALL 不可撤销（操作前需二次确认：第一次按 `X` 进入确认态并在状态栏提示再次按 `X` 确认，第二次按 `X` 执行；`Esc` 或其它输入取消确认态）。避免误删用户文件。
- 规格增量：`library-browsing` 新增「重复曲目保留最佳版本移除副本」需求；`keybinding-system` 新增「重复曲目移除副本键位」需求（键位、帮助、README 生成表）。
- README 重复曲目键位表与功能说明、CHANGELOG 更新。

## Capabilities

- `library-browsing`：重复曲目报告清理动作、状态提示与二次确认语义。
- `keybinding-system`：`X` 键位在重复曲目作用域的注册与帮助/README 生成。

## Non-Goals

- 不删除磁盘上的音频文件（只移除曲库记录与引用）；删除文件属于破坏性文件操作，不在本轮范围。
- 不改变重复身份规则、最佳格式质量排序、排序/倒序持久化或既有 `Enter`/`e`/`E`/`w`/`W`/`L`/`s` 行为。
- 不新增 CLI 旗标（已有 `--prune-orphans` 等维护命令）。

## Impact

- `internal/tui/keymap.go`、`internal/tui/duplicates.go`、`internal/tui/actions_playlist.go`（或 duplicates 内新命令）、`internal/store/db.go`（按 ID 删除曲目方法）、`internal/tui/i18n.go`、README、CHANGELOG、测试与 golden 快照。
